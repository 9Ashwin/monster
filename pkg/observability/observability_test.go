package observability

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func TestGinMiddlewareRecordsMetrics(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(GinMiddleware("test-service"))
	engine.GET("/ping", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ping", nil))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d", rec.Code)
	}

	families, err := Registry().Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	for _, family := range families {
		if family.GetName() != "monster_http_requests_total" {
			continue
		}
		for _, metric := range family.GetMetric() {
			labels := map[string]string{}
			for _, label := range metric.GetLabel() {
				labels[label.GetName()] = label.GetValue()
			}
			if labels["route"] == "/ping" && labels["status"] == "204" && metric.GetCounter().GetValue() >= 1 {
				return
			}
		}
	}
	t.Fatal("monster_http_requests_total did not record GET /ping")
}

func TestHealthHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("ready", func(t *testing.T) {
		engine := gin.New()
		engine.GET("/readyz", HealthHandler("svc", Check{Name: "db", Fn: func(context.Context) error { return nil }}))
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("unavailable", func(t *testing.T) {
		engine := gin.New()
		engine.GET("/readyz", HealthHandler("svc", Check{Name: "db", Fn: func(context.Context) error {
			return context.DeadlineExceeded
		}}))
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

func TestKafkaPropagation(t *testing.T) {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))

	spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
		SpanID:     trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
		TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), spanCtx)

	var headers []kafka.Header
	InjectKafka(ctx, &headers)
	if len(headers) == 0 {
		t.Fatal("no propagation headers were written")
	}

	extracted := trace.SpanContextFromContext(ExtractKafka(context.Background(), headers))
	if extracted.TraceID() != spanCtx.TraceID() || extracted.SpanID() != spanCtx.SpanID() {
		t.Fatalf("extracted %s/%s, want %s/%s", extracted.TraceID(), extracted.SpanID(), spanCtx.TraceID(), spanCtx.SpanID())
	}
}
