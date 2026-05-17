package storagemetrics

import (
	"time"

	"github.com/amirhnajafiz/bedrock-api/internal/storage"
	"github.com/amirhnajafiz/bedrock-api/pkg/metrics"

	"github.com/prometheus/client_golang/prometheus"
)

// StorageMetrics records KV storage operation counts and durations.
type StorageMetrics struct {
	opsTotal   *prometheus.CounterVec
	opDuration *prometheus.HistogramVec
}

// New constructs and registers StorageMetrics.
func New(reg prometheus.Registerer) *StorageMetrics {
	m := &StorageMetrics{
		opsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "storage_ops_total",
			Help:      "Total KV storage operations, by op (get/set/delete/list) and result (ok/err).",
		}, []string{"op", "result"}),
		opDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "storage_op_duration_seconds",
			Help:      "Duration of KV storage operations in seconds, by op.",
			Buckets:   metrics.DefaultDurationBuckets,
		}, []string{"op"}),
	}
	reg.MustRegister(m.opsTotal, m.opDuration)
	return m
}

// OpsTotal exposes the counter for tests.
func (m *StorageMetrics) OpsTotal() *prometheus.CounterVec { return m.opsTotal }

// OpDuration exposes the histogram for tests.
func (m *StorageMetrics) OpDuration() *prometheus.HistogramVec { return m.opDuration }

// Wrap returns a storage.KVStorage that records operation metrics into m
// before delegating to inner. If m is nil, inner is returned unchanged
// (no decorator, no overhead).
func Wrap(inner storage.KVStorage, m *StorageMetrics) storage.KVStorage {
	if m == nil {
		return inner
	}
	return &decorator{inner: inner, m: m}
}

type decorator struct {
	inner storage.KVStorage
	m     *StorageMetrics
}

func (d *decorator) Set(key string, value []byte) error {
	start := time.Now()
	err := d.inner.Set(key, value)
	d.observe("set", err, start)
	return err
}

func (d *decorator) Get(key string) ([]byte, error) {
	start := time.Now()
	v, err := d.inner.Get(key)
	d.observe("get", err, start)
	return v, err
}

func (d *decorator) Delete(key string) error {
	start := time.Now()
	err := d.inner.Delete(key)
	d.observe("delete", err, start)
	return err
}

func (d *decorator) List(wildcard string) ([][]byte, error) {
	start := time.Now()
	v, err := d.inner.List(wildcard)
	d.observe("list", err, start)
	return v, err
}

func (d *decorator) observe(op string, err error, start time.Time) {
	result := "ok"
	if err != nil {
		result = "err"
	}
	d.m.opsTotal.WithLabelValues(op, result).Inc()
	d.m.opDuration.WithLabelValues(op).Observe(time.Since(start).Seconds())
}
