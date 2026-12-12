package mqs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"
	"uuid"

	"github.com/ashwinyue/monster/internal/pkg/meta"
	"github.com/ashwinyue/monster/internal/sms/model"
	"github.com/ashwinyue/monster/internal/sms/store"
	"github.com/ashwinyue/monster/internal/sms/types"
	"github.com/ashwinyue/monster/pkg/log"
	"github.com/ashwinyue/monster/pkg/observability"
)

// UplinkMessageConsumer records messages users send back to the provider.
type UplinkMessageConsumer struct {
	ctx context.Context
	idt IdempotentChecker
	ds  store.IStore
}

// NewUplinkMessageConsumer builds a consumer for the uplink message topic.
func NewUplinkMessageConsumer(ctx context.Context, ds store.IStore, idt IdempotentChecker) *UplinkMessageConsumer {
	return &UplinkMessageConsumer{ctx: ctx, idt: idt, ds: ds}
}

// Consume decodes one Kafka record and stores the interaction.
func (l *UplinkMessageConsumer) Consume(elem any) error {
	val, ok := elem.(kafka.Message)
	if !ok {
		return fmt.Errorf("mqs: unexpected message type %T", elem)
	}

	ctx := observability.ExtractKafka(l.ctx, val.Headers)
	ctx, span := observability.StartConsumerSpan(ctx, "uplink")
	defer span.End()

	var msg types.UplinkMsgRequest
	if err := json.Unmarshal(val.Value, &msg); err != nil {
		observability.SpanError(span, err)
		return fmt.Errorf("mqs: decode uplink message: %w", err)
	}

	err := l.handleSmsRequest(ctx, &msg)
	observability.ObserveConsumer("uplink", consumerResult(err))
	observability.SpanError(span, err)
	return ackDuplicate(err)
}

func (l *UplinkMessageConsumer) handleSmsRequest(ctx context.Context, msg *types.UplinkMsgRequest) error {
	owned, err := l.idt.Check(ctx, msg.RequestId)
	if err != nil {
		return err
	}
	if !owned {
		return errDuplicate
	}

	filter := map[string]any{
		"mobile":       msg.PhoneNumber,
		"content":      msg.Content,
		"receive_time": msg.SendTime,
	}
	count, _, err := l.ds.Interactions().List(ctx, meta.WithFilter(filter))
	if err != nil {
		return fmt.Errorf("mqs: look up interaction: %w", err)
	}
	if count > 0 {
		log.C(ctx).Infow("uplink already recorded", "mobile", msg.PhoneNumber)
		return nil
	}

	interaction := &model.InteractionM{
		InteractionID: uuid.New().String(),
		Mobile:        msg.PhoneNumber,
		Content:       msg.Content,
		Param:         msg.DestCode,
		Provider:      "AILIYUN",
	}
	if err := l.ds.Interactions().Create(ctx, interaction); err != nil {
		return fmt.Errorf("mqs: create interaction: %w", err)
	}

	log.C(ctx).Infow("uplink recorded", "interactionId", interaction.InteractionID)
	return nil
}
