package message

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"

	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/log"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/types"
)

// CodeVerify checks a user-supplied verification code.
//
// The code is single use, and a failed guess burns one of the attempts
// permitted for that code, so a 6-digit code cannot be brute forced within
// its lifetime.
func (b *messageBiz) CodeVerify(ctx context.Context, rq *v1.VerifyCodeRequest) error {
	key := types.WrapperCode(rq.TemplateCode, rq.Mobile)

	code, err := b.rds.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return errno.ErrVerifyCodeNotFound
	}
	if err != nil {
		return fmt.Errorf("verify: read code: %w", err)
	}

	attemptKey := key + ":attempts"
	attempts, err := b.rds.Incr(ctx, attemptKey).Result()
	if err != nil {
		return fmt.Errorf("verify: count attempt: %w", err)
	}
	if attempts == 1 {
		if err := b.rds.Expire(ctx, attemptKey, types.CodeTTL).Err(); err != nil {
			return fmt.Errorf("verify: set attempt ttl: %w", err)
		}
	}
	if attempts > types.MaxVerifyAttempts {
		if err := b.rds.Del(ctx, key, attemptKey).Err(); err != nil {
			log.C(ctx).Warnf("verify: delete burnt code %s: %v", key, err)
		}
		return errno.ErrVerifyCodeTooManyTries
	}

	if subtle.ConstantTimeCompare([]byte(code), []byte(rq.Code)) != 1 {
		return errno.ErrVerifyCodeIncorrect
	}

	if err := b.rds.Del(ctx, key, attemptKey).Err(); err != nil {
		return fmt.Errorf("verify: consume code: %w", err)
	}
	return nil
}
