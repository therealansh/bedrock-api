package workermetrics

import (
	"time"

	"github.com/amirhnajafiz/bedrock-api/pkg/metrics"

	"github.com/prometheus/client_golang/prometheus"
)

// WorkerMetrics records execution metrics for background ticker-based workers.
type WorkerMetrics struct {
	ticksTotal   *prometheus.CounterVec
	errorsTotal  *prometheus.CounterVec
	tickDuration *prometheus.HistogramVec
}

// New constructs and registers WorkerMetrics. The `worker` label takes one of
// a small bounded set of values defined by the caller (e.g. "expired_sessions",
// "dockerd_health", "cleanup").
func New(reg prometheus.Registerer) *WorkerMetrics {
	m := &WorkerMetrics{
		ticksTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "worker_ticks_total",
			Help:      "Total number of ticks executed by background workers, by worker name.",
		}, []string{"worker"}),
		errorsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "worker_errors_total",
			Help:      "Total number of errors encountered by background workers, by worker name.",
		}, []string{"worker"}),
		tickDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "worker_tick_duration_seconds",
			Help:      "Duration of a single worker tick in seconds, by worker name.",
			Buckets:   metrics.DefaultDurationBuckets,
		}, []string{"worker"}),
	}
	reg.MustRegister(m.ticksTotal, m.errorsTotal, m.tickDuration)
	return m
}

// ObserveTick records a completed tick of the named worker.
// It is safe to call on a nil receiver; that no-ops.
func (m *WorkerMetrics) ObserveTick(worker string, d time.Duration) {
	if m == nil {
		return
	}
	m.ticksTotal.WithLabelValues(worker).Inc()
	m.tickDuration.WithLabelValues(worker).Observe(d.Seconds())
}

// IncError increments the error counter for the named worker.
// It is safe to call on a nil receiver; that no-ops.
func (m *WorkerMetrics) IncError(worker string) {
	if m == nil {
		return
	}
	m.errorsTotal.WithLabelValues(worker).Inc()
}

// TicksTotal exposes the counter for tests.
func (m *WorkerMetrics) TicksTotal() *prometheus.CounterVec { return m.ticksTotal }

// ErrorsTotal exposes the counter for tests.
func (m *WorkerMetrics) ErrorsTotal() *prometheus.CounterVec { return m.errorsTotal }
