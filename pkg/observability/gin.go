package observability

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"
)

// GinMiddleware starts a server span for every request and records HTTP
// metrics. Register it before routes.
func GinMiddleware(service string) gin.HandlerFunc {
	tracer := otel.Tracer("monster/http")
	propagator := otel.GetTextMapPropagator()

	return func(c *gin.Context) {
		start := time.Now()
		ctx := propagator.Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))
		route := c.FullPath()

		ctx, span := tracer.Start(ctx, requestSpanName(c.Request.Method, route),
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(
				semconv.ServiceName(service),
				semconv.HTTPRequestMethodKey.String(c.Request.Method),
				semconv.URLPath(c.Request.URL.Path),
			),
		)
		defer span.End()
		c.Request = c.Request.WithContext(ctx)

		c.Next()

		status := c.Writer.Status()
		span.SetAttributes(semconv.HTTPResponseStatusCode(status))
		if status >= http.StatusInternalServerError {
			span.SetStatus(codes.Error, http.StatusText(status))
		}
		if route == "" {
			route = "unmatched"
		}
		ObserveHTTP(service, c.Request.Method, route, strconv.Itoa(status), time.Since(start))
	}
}

func requestSpanName(method, route string) string {
	if route == "" {
		return method
	}
	return method + " " + route
}

// Check is a dependency readiness probe.
type Check struct {
	Name string
	Fn   func(context.Context) error
}

// HealthHandler reports liveness (no checks) or readiness (all checks).
func HealthHandler(service string, checks ...Check) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		body := gin.H{"status": "ok", "service": service}
		status := http.StatusOK

		if len(checks) > 0 {
			results := make(map[string]string, len(checks))
			for _, check := range checks {
				if err := check.Fn(ctx); err != nil {
					results[check.Name] = err.Error()
					status = http.StatusServiceUnavailable
					continue
				}
				results[check.Name] = "ok"
			}
			body["checks"] = results
		}

		if status != http.StatusOK {
			body["status"] = "unavailable"
		}
		c.JSON(status, body)
	}
}

// RegisterEndpoints mounts /metrics, /healthz and /readyz on g. The readiness
// probe runs every check; liveness always succeeds so a broken dependency does
// not trigger a restart loop.
func RegisterEndpoints(g *gin.Engine, service string, checks ...Check) {
	g.GET("/metrics", gin.WrapH(Handler()))
	g.GET("/healthz", HealthHandler(service))
	g.GET("/readyz", HealthHandler(service, checks...))
}

// SpanError records err on span without changing the response.
func SpanError(span trace.Span, err error) {
	if err == nil {
		return
	}
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}
