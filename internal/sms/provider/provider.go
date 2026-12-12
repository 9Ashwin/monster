package provider

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/sony/gobreaker/v2"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/ashwinyue/monster/internal/sms/types"
	"github.com/ashwinyue/monster/pkg/log"
	"github.com/ashwinyue/monster/pkg/observability"
)

const (
	// sendAttempts is the total number of tries per provider call (1 retry).
	sendAttempts = 2
	// breaker cooldown values: five consecutive failures open the circuit for
	// 30 seconds, then a single probe request is allowed through.
	breakerInterval = 30 * time.Second
	breakerTimeout  = 30 * time.Second
	breakerFailures = 5
)

// TemplateMsgResponse is the provider's answer to one send request.
type TemplateMsgResponse struct {
	Code      string
	Message   string
	BizId     string
	RequestId string
}

// Provider is one SMS vendor adapter. Implementations are pure I/O: they must
// not persist history or make retry decisions.
type Provider interface {
	// Type returns the provider type.
	Type() types.ProviderType
	// Send sends a message.
	Send(ctx context.Context, rq *types.TemplateMsgRequest) (TemplateMsgResponse, error)
}

// ProviderFactory owns the registered providers, their circuit breakers and
// the retry policy. Callers use Send; provider lookup stays internal.
type ProviderFactory struct {
	providers map[types.ProviderType]Provider
	breakers  map[types.ProviderType]*gobreaker.CircuitBreaker[TemplateMsgResponse]
}

// NewProviderFactory creates an empty factory.
func NewProviderFactory() *ProviderFactory {
	return &ProviderFactory{
		providers: make(map[types.ProviderType]Provider),
		breakers:  make(map[types.ProviderType]*gobreaker.CircuitBreaker[TemplateMsgResponse]),
	}
}

// RegisterProvider registers a provider and its circuit breaker.
func (f *ProviderFactory) RegisterProvider(providerType types.ProviderType, provider Provider) {
	f.providers[providerType] = provider
	f.breakers[providerType] = gobreaker.NewCircuitBreaker[TemplateMsgResponse](gobreaker.Settings{
		Name:        string(providerType),
		MaxRequests: 3,
		Interval:    breakerInterval,
		Timeout:     breakerTimeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= breakerFailures
		},
		OnStateChange: func(name string, from, to gobreaker.State) {
			log.Infow("provider circuit breaker changed state",
				"provider", name, "from", from.String(), "to", to.String())
		},
	})
}

// Send delivers rq through the named provider with retry and a circuit breaker.
//
// The breaker counts each attempt, so a persistently failing provider opens it
// without waiting for the Kafka consumer to notice.
func (f *ProviderFactory) Send(ctx context.Context, providerType types.ProviderType, rq *types.TemplateMsgRequest) (TemplateMsgResponse, error) {
	provider, err := f.GetSMSTemplateProvider(providerType)
	if err != nil {
		return TemplateMsgResponse{}, err
	}

	breaker := f.breakers[providerType]
	ctx, span := observability.StartSpan(ctx, "provider.send", trace.SpanKindClient,
		attribute.String("provider.type", string(providerType)),
		attribute.String("sms.template_code", rq.TemplateCode),
	)
	defer span.End()

	start := time.Now()
	var lastErr error

	for attempt := 1; attempt <= sendAttempts; attempt++ {
		resp, err := breaker.Execute(func() (TemplateMsgResponse, error) {
			return provider.Send(ctx, rq)
		})
		if err == nil {
			observability.ObserveProvider(string(providerType), nil, time.Since(start))
			return resp, nil
		}
		lastErr = err

		// An open circuit is not worth retrying: wait for the probe window.
		if errors.Is(err, gobreaker.ErrOpenState) || errors.Is(err, gobreaker.ErrTooManyRequests) {
			break
		}
		if attempt < sendAttempts {
			select {
			case <-ctx.Done():
				lastErr = ctx.Err()
				attempt = sendAttempts
			case <-time.After(time.Duration(attempt) * 100 * time.Millisecond):
			}
		}
	}

	observability.ObserveProvider(string(providerType), lastErr, time.Since(start))
	observability.SpanError(span, lastErr)
	return TemplateMsgResponse{}, lastErr
}

// GetSMSTemplateProvider looks up a registered provider.
func (f *ProviderFactory) GetSMSTemplateProvider(providerType types.ProviderType) (Provider, error) {
	provider, exists := f.providers[providerType]
	if !exists {
		return nil, fmt.Errorf("no provider match for type %s", providerType)
	}
	return provider, nil
}
