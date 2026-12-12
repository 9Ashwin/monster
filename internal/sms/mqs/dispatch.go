package mqs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ashwinyue/monster/internal/sms/model"
	factory "github.com/ashwinyue/monster/internal/sms/provider"
	"github.com/ashwinyue/monster/internal/sms/types"
)

// ErrDeliveryFailed means no configured provider accepted the message.
var ErrDeliveryFailed = errors.New("mqs: all providers failed")

// deliver sends msg through the configured providers in order and stops at the
// first success. The returned history record describes the attempt and is owned
// by the caller, so every attempt is persisted exactly once.
func deliver(ctx context.Context, providers *factory.ProviderFactory, msg *types.TemplateMsgRequest) (*model.HistoryM, error) {
	history := &model.HistoryM{
		Mobile:            msg.PhoneNumber,
		SendTime:          time.Now(),
		Content:           msg.Content,
		MessageTemplateID: msg.TemplateID,
	}

	var errs []error
	for _, name := range msg.Providers {
		provider, err := providers.GetSMSTemplateProvider(types.ProviderType(name))
		if err != nil {
			errs = append(errs, err)
			continue
		}

		result, err := provider.Send(ctx, msg)
		if err != nil {
			errs = append(errs, fmt.Errorf("provider %s: %w", name, err))
			continue
		}

		history.Status = types.StatusSuccess
		history.MessageID = result.BizId
		history.Code = result.Code
		history.Message = result.Message
		return history, nil
	}

	history.Status = types.StatusFailed
	history.Message = errors.Join(errs...).Error()
	if len(errs) == 0 {
		history.Message = "no provider configured"
	}
	return history, errors.Join(append([]error{ErrDeliveryFailed}, errs...)...)
}

// IdempotentChecker is the subset of idempotent behaviour consumers use.
type IdempotentChecker interface {
	Check(ctx context.Context, token string) (bool, error)
	Release(ctx context.Context, token string) error
}
