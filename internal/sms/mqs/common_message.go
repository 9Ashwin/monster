package mqs

import (
	"context"

	factory "github.com/ashwinyue/monster/internal/sms/provider"
	"github.com/ashwinyue/monster/internal/sms/writer"
)

// CommonMessageConsumer delivers non-verification messages.
type CommonMessageConsumer struct {
	core *consumer
}

// NewCommonMessageConsumer builds a consumer for the common message topic.
func NewCommonMessageConsumer(ctx context.Context, providers *factory.ProviderFactory, idt IdempotentChecker, logger *writer.Writer) *CommonMessageConsumer {
	return &CommonMessageConsumer{core: newConsumer(ctx, "common", providers, idt, logger)}
}

// Consume decodes one Kafka record and delivers it.
func (l *CommonMessageConsumer) Consume(elem any) error {
	return l.core.Consume(elem)
}
