package checker

import (
	"context"
	"fmt"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/types"
)

// MessageCountForTemplateRule caps how many messages a template may send
// within the counter's lifetime (24h).
type MessageCountForTemplateRule struct {
	rds Redis
}

// NewMessageCountForTemplateRule builds the per-template counter rule.
func NewMessageCountForTemplateRule(rds Redis) *MessageCountForTemplateRule {
	return &MessageCountForTemplateRule{rds: rds}
}

var _ Rule = (*MessageCountForTemplateRule)(nil)

func (m *MessageCountForTemplateRule) isValid(ctx context.Context, rq *Request) error {
	key := types.WrapperTemplateCount(rq.TemplateCode)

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
		return errno.ErrTemplateCount
	}
	return nil
}
