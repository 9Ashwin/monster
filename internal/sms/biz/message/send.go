package message

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	v1 "github.com/ashwinyue/monster/pkg/api/sms/v1"
	"github.com/ashwinyue/monster/pkg/id"
	"github.com/ashwinyue/monster/pkg/log"

	"github.com/ashwinyue/monster/internal/pkg/errno"
	"github.com/ashwinyue/monster/internal/sms/checker"
	"github.com/ashwinyue/monster/internal/sms/model"
	"github.com/ashwinyue/monster/internal/sms/types"
)

// Send validates a message against the template's rate-limit rules, issues a
// verification code when the template requires one, and hands the message to
// the async pipeline. It only reports success once the message is queued.
func (b *messageBiz) Send(ctx context.Context, rq *v1.SendMessageRequest) error {
	tm, err := b.template(ctx, rq.TemplateCode)
	if err != nil {
		return err
	}

	cfgList, err := b.configurations(ctx, rq.TemplateCode)
	if err != nil {
		return err
	}

	if err := b.rule.CheckRules(ctx, &checker.Request{
		Mobile:       rq.Mobile,
		TemplateCode: rq.TemplateCode,
	}, cfgList); err != nil {
		b.recordFailure(ctx, rq, tm, err)
		return err
	}

	if tm.Type == types.VerificationMessage {
		code, err := id.RandomNumeric(6)
		if err != nil {
			return err
		}
		key := types.WrapperCode(rq.TemplateCode, rq.Mobile)
		if err := b.rds.Set(ctx, key, code, types.CodeTTL).Err(); err != nil {
			return fmt.Errorf("send: cache verification code: %w", err)
		}
		rq.Code = code
	}

	requestID, err := b.idt.Token(ctx)
	if err != nil {
		return err
	}
	if requestID == "" {
		log.C(ctx).Warnw("idempotency is disabled because redis is not configured")
	}

	msg := types.TemplateMsgRequest{
		PhoneNumber:  rq.Mobile,
		SendTime:     time.Now().Format(time.RFC3339),
		Content:      tm.Content,
		SignName:     firstNonEmpty(rq.Brand, tm.Sign),
		RequestId:    requestID,
		TemplateCode: tm.TemplateCode,
		TemplateID:   tm.ID,
		Providers:    splitList(tm.Providers),
	}
	if err := b.logger.WriteMessage(ctx, &msg, tm.Type); err != nil {
		b.recordFailure(ctx, rq, tm, err)
		return fmt.Errorf("send: enqueue message: %w", err)
	}

	return nil
}

// template loads a template through the cache-aside pattern. Cache failures are
// degraded to a database read; database and corruption errors are returned so
// the caller never mistakes "unknown" for "missing".
func (b *messageBiz) template(ctx context.Context, templateCode string) (*model.TemplateM, error) {
	key := types.WrapperTemplate(templateCode)

	cached, err := b.rds.Get(ctx, key).Result()
	switch {
	case err == nil:
		tm := &model.TemplateM{}
		if uerr := json.Unmarshal([]byte(cached), tm); uerr == nil {
			return tm, nil
		}
		log.C(ctx).Warnf("send: dropping corrupt cache entry %s", key)
		if derr := b.rds.Del(ctx, key).Err(); derr != nil {
			log.C(ctx).Warnf("send: delete corrupt cache entry %s: %v", key, derr)
		}
	case errors.Is(err, redis.Nil):
		// Cache miss: fall through to the database.
	default:
		log.C(ctx).Warnf("send: read cache %s: %v (falling back to db)", key, err)
	}

	tm, err := b.ds.Templates().Fetch(ctx, map[string]any{"template_code": templateCode})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errno.ErrTemplateNotFound
		}
		return nil, fmt.Errorf("send: fetch template %q: %w", templateCode, err)
	}

	if payload, merr := json.Marshal(tm); merr != nil {
		log.C(ctx).Warnf("send: marshal template %q: %v", templateCode, merr)
	} else if serr := b.rds.Set(ctx, key, payload, types.LimitLeftTime).Err(); serr != nil {
		log.C(ctx).Warnf("send: cache template %q: %v", templateCode, serr)
	}

	return tm, nil
}

// configurations returns the rate-limit rows for a template, using the same
// cache-aside policy as template().
func (b *messageBiz) configurations(ctx context.Context, templateCode string) ([]*model.ConfigurationM, error) {
	key := types.WrapperTemplateCfg(templateCode)

	cached, err := b.rds.Get(ctx, key).Result()
	switch {
	case err == nil:
		var list []*model.ConfigurationM
		if uerr := json.Unmarshal([]byte(cached), &list); uerr == nil {
			return list, nil
		}
		log.C(ctx).Warnf("send: dropping corrupt cache entry %s", key)
		if derr := b.rds.Del(ctx, key).Err(); derr != nil {
			log.C(ctx).Warnf("send: delete corrupt cache entry %s: %v", key, derr)
		}
	case errors.Is(err, redis.Nil):
		// Cache miss.
	default:
		log.C(ctx).Warnf("send: read cache %s: %v (falling back to db)", key, err)
	}

	_, list, err := b.ds.Configurations().List(ctx, templateCode)
	if err != nil {
		return nil, fmt.Errorf("send: list configurations for %q: %w", templateCode, err)
	}
	if len(list) == 0 {
		return nil, errno.ErrConfigurationNotFound
	}

	if payload, merr := json.Marshal(list); merr != nil {
		log.C(ctx).Warnf("send: marshal configurations %q: %v", templateCode, merr)
	} else if serr := b.rds.Set(ctx, key, payload, types.LimitLeftTime).Err(); serr != nil {
		log.C(ctx).Warnf("send: cache configurations %q: %v", templateCode, serr)
	}

	return list, nil
}

// recordFailure writes a history row so rejected or failed sends stay auditable.
func (b *messageBiz) recordFailure(ctx context.Context, rq *v1.SendMessageRequest, tm *model.TemplateM, cause error) {
	history := &model.HistoryM{
		Mobile:            maskPhone(rq.Mobile),
		SendTime:          time.Now(),
		Status:            types.ErrorStatus,
		Message:           cause.Error(),
		Content:           tm.Content,
		MessageTemplateID: tm.ID,
	}
	if err := b.logger.WriterHistory(ctx, history); err != nil {
		log.Errorw(err, "Failed to record failed message history")
	}
}

func maskPhone(phone string) string {
	if len(phone) < 8 {
		return phone
	}
	return phone[:3] + "****" + phone[7:]
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func splitList(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
