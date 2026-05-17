package sessionmetrics_test

import (
	"testing"
	"time"

	"github.com/amirhnajafiz/bedrock-api/internal/metrics/sessionmetrics"
	"github.com/amirhnajafiz/bedrock-api/pkg/enums"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestIncCreatedCounter(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := sessionmetrics.New(reg)

	m.IncCreated()
	m.IncCreated()
	m.IncCreated()

	if got := testutil.ToFloat64(m.SessionsCreated()); got != 3 {
		t.Errorf("sessions_created_total = %v, want 3", got)
	}
}

func TestObserveCompletedRecordsCounterAndHistogram(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := sessionmetrics.New(reg)

	m.ObserveCompleted(enums.SessionStatusFinished, 12*time.Second)
	m.ObserveCompleted(enums.SessionStatusFailed, 3*time.Second)
	m.ObserveCompleted(enums.SessionStatusFinished, 7*time.Second)

	if got := testutil.ToFloat64(m.SessionsCompleted().WithLabelValues("finished")); got != 2 {
		t.Errorf("sessions_completed_total{finished} = %v, want 2", got)
	}
	if got := testutil.ToFloat64(m.SessionsCompleted().WithLabelValues("failed")); got != 1 {
		t.Errorf("sessions_completed_total{failed} = %v, want 1", got)
	}
}

func TestObserveCompletedIgnoresNonTerminalStatuses(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := sessionmetrics.New(reg)

	m.ObserveCompleted(enums.SessionStatusPending, time.Second)
	m.ObserveCompleted(enums.SessionStatusRunning, time.Second)

	// No counter for these statuses; no histogram observation either.
	if got := testutil.ToFloat64(m.SessionsCompleted().WithLabelValues("pending")); got != 0 {
		t.Errorf("sessions_completed_total{pending} = %v, want 0", got)
	}
}

func TestSetByStatusOverwritesGauge(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := sessionmetrics.New(reg)

	m.SetByStatus(enums.SessionStatusRunning, 5)
	m.SetByStatus(enums.SessionStatusRunning, 2)

	if got := testutil.ToFloat64(m.SessionsByStatus().WithLabelValues("running")); got != 2 {
		t.Errorf("sessions_by_status{running} = %v, want 2", got)
	}
}

func TestSetDockerdWorkersAndSessions(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := sessionmetrics.New(reg)

	m.SetDockerdWorkers("registered", 3)
	m.SetDockerdWorkers("healthy", 2)
	m.SetDockerdSessions("dockerd-1", 4)

	if got := testutil.ToFloat64(m.DockerdWorkers().WithLabelValues("healthy")); got != 2 {
		t.Errorf("dockerd_workers{healthy} = %v, want 2", got)
	}
	if got := testutil.ToFloat64(m.DockerdSessions().WithLabelValues("dockerd-1")); got != 4 {
		t.Errorf("dockerd_sessions{dockerd-1} = %v, want 4", got)
	}
}

func TestMethodsAreNilSafe(t *testing.T) {
	var m *sessionmetrics.SessionMetrics
	m.IncCreated()
	m.ObserveCompleted(enums.SessionStatusFinished, time.Second)
	m.SetByStatus(enums.SessionStatusRunning, 1)
	m.SetDockerdWorkers("healthy", 1)
	m.SetDockerdSessions("d1", 1)
}
