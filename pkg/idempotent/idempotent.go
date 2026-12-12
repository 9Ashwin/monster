package idempotent

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/ashwinyue/monster/pkg/log"
)

// consumeScript atomically reads and deletes the token, returning 1 only for
// the caller that observed (and therefore consumed) it. Concurrent consumers
// get 0, so exactly one of them proceeds.
const consumeScript = `
local current = redis.call('GET', KEYS[1])
if not current then
  return 0
end
redis.call('DEL', KEYS[1])
return 1
`

// Idempotent issues single-use tokens and consumes them exactly once.
type Idempotent struct {
	ops Options
}

// New builds an Idempotent from functional options.
func New(options ...func(*Options)) *Idempotent {
	ops := getOptionsOrSetDefault(nil)
	for _, f := range options {
		f(ops)
	}
	return &Idempotent{ops: *ops}
}

// Token issues a single-use token. The returned error means the token could not
// be persisted, so the caller must not enqueue work that depends on it —
// otherwise the consumer's Check fails and the work is dropped.
func (i *Idempotent) Token(ctx context.Context) (string, error) {
	if i.ops.redis == nil {
		log.C(ctx).Warnw("please enable redis, otherwise the idempotent is invalid")
		return "", nil
	}

	token := uuid.NewString()
	if err := i.ops.redis.Set(ctx, i.key(token), true, i.ttl()).Err(); err != nil {
		return "", fmt.Errorf("idempotent: persist token: %w", err)
	}
	return token, nil
}

// Check reports whether token has not been consumed yet, and consumes it if so.
// An error means the check could not be performed (Redis unavailable); the
// caller should retry rather than treat the work as a duplicate.
func (i *Idempotent) Check(ctx context.Context, token string) (bool, error) {
	if i.ops.redis == nil {
		log.C(ctx).Warnw("please enable redis, otherwise the idempotent is invalid")
		return true, nil
	}
	if token == "" {
		return true, nil
	}

	res, err := i.ops.redis.Eval(ctx, consumeScript, []string{i.key(token)}).Int()
	if err != nil {
		return false, fmt.Errorf("idempotent: consume token: %w", err)
	}
	return res == 1, nil
}

// Release hands a consumed token back so a failed attempt can be retried.
func (i *Idempotent) Release(ctx context.Context, token string) error {
	if i.ops.redis == nil || token == "" {
		return nil
	}
	if err := i.ops.redis.Set(ctx, i.key(token), true, i.ttl()).Err(); err != nil {
		return fmt.Errorf("idempotent: release token: %w", err)
	}
	return nil
}

func (i *Idempotent) key(token string) string {
	return fmt.Sprintf("%s_%s", i.ops.prefix, token)
}

func (i *Idempotent) ttl() time.Duration {
	return time.Duration(i.ops.expire) * time.Minute
}
