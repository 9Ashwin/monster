package mqs

import (
	"context"

	factory "github.com/ashwinyue/monster/internal/sms/provider"
	"github.com/ashwinyue/monster/internal/sms/writer"
)

// VerifyMessageConsumer delivers verification-code messages.
type VerifyMessageConsumer struct {
	core *consumer
}

// NewVerifyMessageConsumer builds a consumer for the verification message topic.
func NewVerifyMessageConsumer(ctx context.Context, providers *factory.ProviderFactory, idt IdempotentChecker, logger *writer.Writer) *VerifyMessageConsumer {
	return &VerifyMessageConsumer{core: newConsumer(ctx, "verify", providers, idt, logger)}
}

// Consume decodes one Kafka record and delivers it.
func (l *VerifyMessageConsumer) Consume(elem any) error {
	return l.core.Consume(elem)
}
