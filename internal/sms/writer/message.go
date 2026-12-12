package writer

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"

	"github.com/ashwinyue/monster/internal/sms/types"
	"github.com/ashwinyue/monster/pkg/observability"
)

// WriteMessage publishes a template message to the topic matching its type.
//
// Verification messages go to the verification topic and everything else to
// the common topic; the previous branch had these two swapped.
func (l *Writer) WriteMessage(ctx context.Context, msg *types.TemplateMsgRequest, messageType string) error {
	writer := l.commonWriter
	if messageType == types.VerificationMessage {
		writer = l.verifyWriter
	}

	ctx, span := observability.StartProducerSpan(ctx, writer.Topic)
	defer span.End()

	payload, err := json.Marshal(msg)
	if err != nil {
		observability.SpanError(span, err)
		return fmt.Errorf("writer: marshal message: %w", err)
	}

	var headers []kafka.Header
	observability.InjectKafka(ctx, &headers)

	if err := writer.WriteMessages(ctx, kafka.Message{Value: payload, Headers: headers}); err != nil {
		observability.SpanError(span, err)
		return fmt.Errorf("writer: publish to %s: %w", writer.Topic, err)
	}
	return nil
}

// WriteUplinkMessage publishes an uplink message.
func (l *Writer) WriteUplinkMessage(ctx context.Context, msg *types.UplinkMsgRequest) error {
	ctx, span := observability.StartProducerSpan(ctx, l.uplinkWriter.Topic)
	defer span.End()

	payload, err := json.Marshal(msg)
	if err != nil {
		observability.SpanError(span, err)
		return fmt.Errorf("writer: marshal uplink: %w", err)
	}

	var headers []kafka.Header
	observability.InjectKafka(ctx, &headers)

	if err := l.uplinkWriter.WriteMessages(ctx, kafka.Message{Value: payload, Headers: headers}); err != nil {
		observability.SpanError(span, err)
		return fmt.Errorf("writer: publish uplink: %w", err)
	}
	return nil
}
