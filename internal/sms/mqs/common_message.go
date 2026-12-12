package mqs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"

	factory "github.com/ashwinyue/monster/internal/sms/provider"
	"github.com/ashwinyue/monster/internal/sms/types"
	"github.com/ashwinyue/monster/internal/sms/writer"
	"github.com/ashwinyue/monster/pkg/log"
)

// CommonMessageConsumer delivers non-verification messages.
type CommonMessageConsumer struct {
	ctx       context.Context
	idt       IdempotentChecker
	logger    *writer.Writer
	providers *factory.ProviderFactory
}

// NewCommonMessageConsumer builds a consumer for the common message topic.
func NewCommonMessageConsumer(ctx context.Context, providers *factory.ProviderFactory, idt IdempotentChecker, logger *writer.Writer) *CommonMessageConsumer {
	return &CommonMessageConsumer{
		ctx:       ctx,
		idt:       idt,
		logger:    logger,
		providers: providers,
	}
}

// Consume decodes one Kafka record and delivers it.
func (l *CommonMessageConsumer) Consume(elem any) error {
	val, ok := elem.(kafka.Message)
	if !ok {
		return fmt.Errorf("mqs: unexpected message type %T", elem)
	}

	var msg types.TemplateMsgRequest
	if err := json.Unmarshal(val.Value, &msg); err != nil {
		return fmt.Errorf("mqs: decode message: %w", err)
	}
	if msg.TemplateCode == "" {
		return fmt.Errorf("mqs: message has no template code")
	}

	return l.handleSmsRequest(l.ctx, &msg)
}

func (l *CommonMessageConsumer) handleSmsRequest(ctx context.Context, msg *types.TemplateMsgRequest) error {
	owned, err := l.idt.Check(ctx, msg.RequestId)
	if err != nil {
		return err
	}
	if !owned {
		log.C(ctx).Infow("duplicate message skipped", "requestId", msg.RequestId)
		return nil
	}

	history, deliverErr := deliver(ctx, l.providers, msg)
	if deliverErr != nil {
		// Hand the token back so a later delivery attempt can proceed.
		if rerr := l.idt.Release(ctx, msg.RequestId); rerr != nil {
			log.Errorw(rerr, "failed to release idempotency token")
		}
	} else {
		log.C(ctx).Infow("sms delivered", "requestId", msg.RequestId, "bizId", history.MessageID)
	}

	if herr := l.logger.WriterHistory(ctx, history); herr != nil {
		log.Errorw(herr, "failed to record sms history")
	}
	return deliverErr
}
