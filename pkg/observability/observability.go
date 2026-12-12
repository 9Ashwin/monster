// Package observability wires tracing, metrics and health checks for every
// service in one place.
//
// Tracing is OTLP/gRPC and opt-in: set OTLPEndpoint (or pass it in Config) to
// export spans; without an endpoint spans are still created and propagated but
// discarded. Metrics are always collected and served from /metrics.
package observability

import (
	"context"
	"os"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"
)

// Config controls telemetry initialization.
type Config struct {
	// ServiceName is reported as service.name on every span and metric.
	ServiceName string
	// Env is reported as deployment.environment.name.
	Env string
	// OTLPEndpoint is the OTLP/gRPC collector address (host:port). Empty
	// disables export while keeping local spans and propagation.
	OTLPEndpoint string
	// SampleRatio is the head sampling ratio; values <= 0 mean "always on".
	SampleRatio float64
}

// StartSpan starts a span with the given kind and attributes.
func StartSpan(ctx context.Context, name string, kind trace.SpanKind, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return otel.Tracer("monster").Start(ctx, name, trace.WithSpanKind(kind), trace.WithAttributes(attrs...))
}

// Shutdown flushes and stops the tracer provider.
type Shutdown func(context.Context) error

// Init installs the global tracer provider and text map propagator. It is safe
// to call once per process before serving traffic.
func Init(ctx context.Context, cfg Config) (Shutdown, error) {
	if cfg.ServiceName == "" {
		cfg.ServiceName = os.Getenv("OTEL_SERVICE_NAME")
	}
	if cfg.ServiceName == "" {
		cfg.ServiceName = "monster"
	}
	if cfg.OTLPEndpoint == "" {
		cfg.OTLPEndpoint = os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	}
	if cfg.Env == "" {
		cfg.Env = os.Getenv("MONSTER_ENV")
	}
	if cfg.Env == "" {
		cfg.Env = "dev"
	}
	if cfg.SampleRatio <= 0 {
		cfg.SampleRatio = 1
	}

	res, err := resource.Merge(resource.Default(), resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(cfg.ServiceName),
		semconv.DeploymentEnvironmentNameKey.String(cfg.Env),
	))
	if err != nil {
		return nil, err
	}

	opts := []tracesdk.TracerProviderOption{
		tracesdk.WithResource(res),
		tracesdk.WithSampler(tracesdk.ParentBased(tracesdk.TraceIDRatioBased(cfg.SampleRatio))),
	}

	if cfg.OTLPEndpoint != "" {
		exporter, err := newExporter(ctx, cfg.OTLPEndpoint)
		if err != nil {
			return nil, err
		}
		opts = append(opts, tracesdk.WithBatcher(exporter,
			tracesdk.WithBatchTimeout(2*time.Second),
			tracesdk.WithExportTimeout(5*time.Second),
		))
	}

	tp := tracesdk.NewTracerProvider(opts...)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tp.Shutdown, nil
}

func newExporter(ctx context.Context, endpoint string) (tracesdk.SpanExporter, error) {
	// "stdout" is a local debugging sink: spans are printed as JSON, which is
	// enough to verify propagation without running a collector.
	if endpoint == "stdout" {
		return stdouttrace.New(stdouttrace.WithPrettyPrint())
	}

	insecure := true
	switch {
	case strings.HasPrefix(endpoint, "https://"):
		insecure = false
		endpoint = strings.TrimPrefix(endpoint, "https://")
	case strings.HasPrefix(endpoint, "http://"):
		endpoint = strings.TrimPrefix(endpoint, "http://")
	}

	opts := []otlptracegrpc.Option{otlptracegrpc.WithEndpoint(endpoint)}
	if insecure {
		opts = append(opts, otlptracegrpc.WithInsecure())
	}
	return otlptracegrpc.New(ctx, opts...)
}
