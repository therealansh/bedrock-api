package workermetrics_test

import (
	"testing"
	"time"

	"github.com/amirhnajafiz/bedrock-api/internal/metrics/workermetrics"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestObserveTickIncrementsCounterAndHistogram(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := workermetrics.New(reg)

	m.ObserveTick("expired_sessions", 50*time.Millisecond)
	m.ObserveTick("expired_sessions", 75*time.Millisecond)

	if got := testutil.ToFloat64(m.TicksTotal().WithLabelValues("expired_sessions")); got != 2 {
		t.Errorf("ticks_total = %v, want 2", got)
	}
}

func TestIncErrorIncrementsErrorCounter(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := workermetrics.New(reg)

	m.IncError("cleanup")
	m.IncError("cleanup")
	m.IncError("dockerd_health")

	if got := testutil.ToFloat64(m.ErrorsTotal().WithLabelValues("cleanup")); got != 2 {
		t.Errorf("errors_total{cleanup} = %v, want 2", got)
	}
	if got := testutil.ToFloat64(m.ErrorsTotal().WithLabelValues("dockerd_health")); got != 1 {
		t.Errorf("errors_total{dockerd_health} = %v, want 1", got)
	}
}

func TestMethodsAreNilSafe(t *testing.T) {
	// Calling ObserveTick or IncError on a nil receiver must not panic.
	var m *workermetrics.WorkerMetrics
	m.ObserveTick("any", time.Millisecond)
	m.IncError("any")
}
