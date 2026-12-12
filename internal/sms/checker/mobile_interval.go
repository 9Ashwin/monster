package checker

import (
	"context"
	"fmt"
	"time"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/types"
)

// intervalScript accepts a send only when the configured interval has elapsed
// since the last *accepted* send, and only then moves the window forward.
// Running the check and the write in one script keeps concurrent requests from
// both passing and prevents rejected requests from refreshing the timestamp.
const intervalScript = `
local now = tonumber(ARGV[1])
local limit = tonumber(ARGV[2])
local ttl = tonumber(ARGV[3])
local last = redis.call('GET', KEYS[1])
if last and (now - tonumber(last)) < limit then
  return 0
end
redis.call('SET', KEYS[1], ARGV[1], 'PX', ttl)
return 1
`

// TimeIntervalForMobileRule enforces a minimum gap between two messages to the
// same mobile number and template.
type TimeIntervalForMobileRule struct {
	rds Redis
}

// NewTimeIntervalForMobileRule builds the per-mobile interval rule.
func NewTimeIntervalForMobileRule(rds Redis) *TimeIntervalForMobileRule {
	return &TimeIntervalForMobileRule{rds: rds}
}

var _ Rule = (*TimeIntervalForMobileRule)(nil)

func (m *TimeIntervalForMobileRule) isValid(ctx context.Context, rq *Request) error {
	key := types.WrapperTimeInterval(rq.TemplateCode, rq.Mobile)
	now := time.Now().UnixMilli()

	allowed, err := m.rds.Eval(ctx, intervalScript, []string{key},
		now, rq.LimitValue, types.LimitLeftTime.Milliseconds()).Int()
	if err != nil {
		return fmt.Errorf("checker: interval check for %s: %w", key, err)
	}
	if allowed != 1 {
		return errno.ErrTimestampCount
	}
	return nil
}
