package httpmetrics

import (
	"github.com/amirhnajafiz/bedrock-api/pkg/metrics"

	"github.com/prometheus/client_golang/prometheus"
)

// HTTPMetrics holds RED-style metrics for the Echo HTTP server.
type HTTPMetrics struct {
	requestsTotal   *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
	inFlight        prometheus.Gauge
}

// New constructs an HTTPMetrics, registering each collector into reg.
func New(reg prometheus.Registerer) *HTTPMetrics {
	m := &HTTPMetrics{
		requestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "http_requests_total",
			Help:      "Total HTTP requests handled, by method, route template, and status class.",
		}, []string{"method", "route", "status_class"}),

		requestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "http_request_duration_seconds",
			Help:      "HTTP request duration in seconds, by method, route template, and status class.",
			Buckets:   metrics.DefaultDurationBuckets,
		}, []string{"method", "route", "status_class"}),

		inFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "http_requests_in_flight",
			Help:      "Current number of HTTP requests being handled.",
		}),
	}

	reg.MustRegister(m.requestsTotal, m.requestDuration, m.inFlight)
	return m
}

// RequestsTotal exposes the counter for tests.
func (m *HTTPMetrics) RequestsTotal() *prometheus.CounterVec { return m.requestsTotal }

// RequestDuration exposes the histogram for tests.
func (m *HTTPMetrics) RequestDuration() *prometheus.HistogramVec { return m.requestDuration }
