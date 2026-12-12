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

// errDuplicate marks a token that another consumer already handled. It is
// acknowledged to Kafka but counted separately from success.
var errDuplicate = errors.New("mqs: duplicate message")

// consumerResult classifies a consume outcome for metrics.
func consumerResult(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, errDuplicate):
		return "duplicate"
	default:
		return "error"
	}
}

// ackDuplicate turns the duplicate sentinel into a successful acknowledgement.
func ackDuplicate(err error) error {
	if errors.Is(err, errDuplicate) {
		return nil
	}
	return err
}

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
		if _, err := providers.GetSMSTemplateProvider(types.ProviderType(name)); err != nil {
			errs = append(errs, err)
			continue
		}

		result, err := providers.Send(ctx, types.ProviderType(name), msg)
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
