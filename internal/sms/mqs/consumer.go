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
	"github.com/ashwinyue/monster/pkg/observability"
)

// consumer holds the shared delivery pipeline for template messages. The
// common and verification topics differ only in their label and their writer
// routing (decided upstream by the message type).
type consumer struct {
	ctx       context.Context
	kind      string
	idt       IdempotentChecker
	logger    *writer.Writer
	providers *factory.ProviderFactory
}

func newConsumer(ctx context.Context, kind string, providers *factory.ProviderFactory, idt IdempotentChecker, logger *writer.Writer) *consumer {
	return &consumer{ctx: ctx, kind: kind, idt: idt, logger: logger, providers: providers}
}

// Consume decodes one Kafka record, continues its trace and delivers it.
func (c *consumer) Consume(elem any) error {
	val, ok := elem.(kafka.Message)
	if !ok {
		return fmt.Errorf("mqs: unexpected message type %T", elem)
	}

	ctx := observability.ExtractKafka(c.ctx, val.Headers)
	ctx, span := observability.StartConsumerSpan(ctx, c.kind)
	defer span.End()

	err := c.consumeRecord(ctx, val.Value)
	result := consumerResult(err)
	observability.ObserveConsumer(c.kind, result)
	observability.SpanError(span, err)

	if result == "duplicate" {
		log.C(ctx).Infow("duplicate message skipped", "kind", c.kind)
	}
	return ackDuplicate(err)
}

func (c *consumer) consumeRecord(ctx context.Context, raw []byte) error {
	var msg types.TemplateMsgRequest
	if err := json.Unmarshal(raw, &msg); err != nil {
		return fmt.Errorf("mqs: decode message: %w", err)
	}
	if msg.TemplateCode == "" {
		return fmt.Errorf("mqs: message has no template code")
	}
	return c.handle(ctx, &msg)
}

func (c *consumer) handle(ctx context.Context, msg *types.TemplateMsgRequest) error {
	owned, err := c.idt.Check(ctx, msg.RequestId)
	if err != nil {
		return err
	}
	if !owned {
		return errDuplicate
	}

	history, deliverErr := deliver(ctx, c.providers, msg)
	if deliverErr != nil {
		// Hand the token back so a later delivery attempt can proceed.
		if rerr := c.idt.Release(ctx, msg.RequestId); rerr != nil {
			log.Errorw(rerr, "failed to release idempotency token")
		}
	} else {
		log.C(ctx).Infow("sms delivered", "kind", c.kind, "requestId", msg.RequestId, "bizId", history.MessageID)
	}

	if herr := c.logger.WriterHistory(ctx, history); herr != nil {
		log.Errorw(herr, "failed to record sms history")
	}
	return deliverErr
}
