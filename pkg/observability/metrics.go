package observability

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	registry = prometheus.NewRegistry()

	httpRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "monster_http_requests_total",
		Help: "HTTP requests processed, by service, method, route and status.",
	}, []string{"service", "method", "route", "status"})

	httpDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "monster_http_request_duration_seconds",
		Help:    "HTTP request latency in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"service", "method", "route"})

	smsRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "monster_sms_requests_total",
		Help: "SMS API operations, by operation and result.",
	}, []string{"operation", "result"})

	rateLimitRejected = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "monster_rate_limit_rejected_total",
		Help: "Requests rejected by a rate-limit rule.",
	}, []string{"rule"})

	providerRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "monster_provider_requests_total",
		Help: "Provider send attempts, by provider and result.",
	}, []string{"provider", "result"})

	providerDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "monster_provider_request_duration_seconds",
		Help:    "Provider send latency in seconds.",
		Buckets: []float64{0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
	}, []string{"provider", "result"})

	consumerMessages = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "monster_consumer_messages_total",
		Help: "Kafka messages consumed, by kind and result.",
	}, []string{"kind", "result"})
)

func init() {
	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		httpRequests,
		httpDuration,
		smsRequests,
		rateLimitRejected,
		providerRequests,
		providerDuration,
		consumerMessages,
	)
}

// Handler serves the Prometheus registry (mount at /metrics).
func Handler() http.Handler {
	return promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
}

// Registry exposes the registry for tests and custom collectors.
func Registry() *prometheus.Registry { return registry }

// ObserveHTTP records one HTTP request.
func ObserveHTTP(service, method, route, status string, d time.Duration) {
	httpRequests.WithLabelValues(service, method, route, status).Inc()
	httpDuration.WithLabelValues(service, method, route).Observe(d.Seconds())
}

// ObserveSMS records an SMS API operation. result is "ok", "rejected" or
// "error".
func ObserveSMS(operation, result string) {
	smsRequests.WithLabelValues(operation, result).Inc()
}

// ObserveRateLimit records a rejection by a specific rule.
func ObserveRateLimit(rule string) {
	rateLimitRejected.WithLabelValues(rule).Inc()
}

// ObserveProvider records one provider attempt.
func ObserveProvider(provider string, err error, d time.Duration) {
	result := "ok"
	if err != nil {
		result = "error"
	}
	providerRequests.WithLabelValues(provider, result).Inc()
	providerDuration.WithLabelValues(provider, result).Observe(d.Seconds())
}

// ObserveConsumer records one consumed Kafka message.
func ObserveConsumer(kind, result string) {
	consumerMessages.WithLabelValues(kind, result).Inc()
}
