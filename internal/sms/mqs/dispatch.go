package mqs

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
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
		Mobile:             msg.PhoneNumber,
		SendTime:           time.Now(),
		Content:            msg.Content,
		MessageTemplateID:  msg.TemplateID,
		ExtCode:            msg.ExtCode,
		Brand:              msg.Brand,
		MarketingProgramID: msg.MarketingProgramID,
		DemanderID:         msg.DemanderID,
		MessageType:        msg.MessageType,
		Region:             msg.Region,
		Parts:              msg.Parts,
	}

	var errs []error
	for _, name := range providerOrder(msg) {
		providerType := types.ProviderType(strings.ToLower(name))
		if _, err := providers.GetSMSTemplateProvider(providerType); err != nil {
			errs = append(errs, err)
			continue
		}

		result, err := providers.Send(ctx, providerType, msg)
		if err != nil {
			errs = append(errs, fmt.Errorf("provider %s: %w", name, err))
			continue
		}

		history.Status = types.StatusSuccess
		history.MessageID = result.BizId
		history.Code = result.Code
		history.Message = result.Message
		history.Provider = strings.ToUpper(name)
		return history, nil
	}

	history.Status = types.StatusFailed
	history.Message = errors.Join(errs...).Error()
	if len(errs) == 0 {
		history.Message = "no provider configured"
	}
	return history, errors.Join(append([]error{ErrDeliveryFailed}, errs...)...)
}

// providerOrder puts the primary provider first, then the fallback list,
// removing duplicates. Provider names are compared case-insensitively.
func providerOrder(msg *types.TemplateMsgRequest) []string {
	order := make([]string, 0, len(msg.Providers)+1)
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		if slices.ContainsFunc(order, func(existing string) bool {
			return strings.EqualFold(existing, name)
		}) {
			return
		}
		order = append(order, name)
	}

	add(msg.Provider)
	for _, name := range msg.Providers {
		add(name)
	}
	return order
}

// IdempotentChecker is the subset of idempotent behaviour consumers use.
type IdempotentChecker interface {
	Check(ctx context.Context, token string) (bool, error)
	Release(ctx context.Context, token string) error
}
