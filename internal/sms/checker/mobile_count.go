package checker

import (
	"context"
	"fmt"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/types"
)

// MessageCountForMobileRule caps how many messages one mobile number may
// receive for a template within the counter's lifetime (24h).
type MessageCountForMobileRule struct {
	rds Redis
}

// NewMessageCountForMobileRule builds the per-mobile counter rule.
func NewMessageCountForMobileRule(rds Redis) *MessageCountForMobileRule {
	return &MessageCountForMobileRule{rds: rds}
}

var _ Rule = (*MessageCountForMobileRule)(nil)

func (m *MessageCountForMobileRule) isValid(ctx context.Context, rq *Request) error {
	key := types.WrapperMobileCount(rq.TemplateCode, rq.Mobile)

	sentCount, err := m.rds.Incr(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("checker: increment %s: %w", key, err)
	}
	if sentCount == 1 {
		if err := m.rds.Expire(ctx, key, types.LimitLeftTime).Err(); err != nil {
			return fmt.Errorf("checker: set ttl for %s: %w", key, err)
		}
	}

	if sentCount > rq.LimitValue {
		return errno.ErrMobileCount
	}
	return nil
}
