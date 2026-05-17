package sessionmetrics

import (
	"time"

	"github.com/amirhnajafiz/bedrock-api/pkg/enums"

	"github.com/prometheus/client_golang/prometheus"
)

// SessionMetrics holds counters, histograms, and gauges describing the
// lifecycle of sessions and the DockerD worker pool.
type SessionMetrics struct {
	sessionsByStatus  *prometheus.GaugeVec
	sessionsCreated   prometheus.Counter
	sessionsCompleted *prometheus.CounterVec
	sessionDuration   prometheus.Histogram
	dockerdWorkers    *prometheus.GaugeVec
	dockerdSessions   *prometheus.GaugeVec
}

// sessionDurationBuckets covers TTLs from seconds to a day, since sessions are
// user-defined workloads with widely varying lifetimes (config.yaml shows TTLs
// like 10s ... 24h).
var sessionDurationBuckets = []float64{
	1, 5, 15, 30, 60, 5 * 60, 15 * 60, 60 * 60, 6 * 60 * 60, 24 * 60 * 60,
}

// New constructs and registers SessionMetrics.
func New(reg prometheus.Registerer) *SessionMetrics {
	m := &SessionMetrics{
		sessionsByStatus: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "sessions_by_status",
			Help:      "Number of sessions currently in each status, reconciled periodically from KV.",
		}, []string{"status"}),
		sessionsCreated: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "sessions_created_total",
			Help:      "Total sessions created.",
		}),
		sessionsCompleted: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "sessions_completed_total",
			Help:      "Total sessions that reached a terminal status, by terminal_status.",
		}, []string{"terminal_status"}),
		sessionDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "session_duration_seconds",
			Help:      "Wall-clock duration of a session from creation to terminal transition.",
			Buckets:   sessionDurationBuckets,
		}),
		dockerdWorkers: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "dockerd_workers",
			Help:      "DockerD worker pool size, by state (registered/healthy).",
		}, []string{"state"}),
		dockerdSessions: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "dockerd_sessions",
			Help:      "Number of non-terminal sessions currently assigned to each DockerD instance.",
		}, []string{"dockerd_id"}),
	}
	reg.MustRegister(
		m.sessionsByStatus,
		m.sessionsCreated,
		m.sessionsCompleted,
		m.sessionDuration,
		m.dockerdWorkers,
		m.dockerdSessions,
	)
	return m
}

// IncCreated records one newly-created session. Safe to call on a nil receiver.
func (m *SessionMetrics) IncCreated() {
	if m == nil {
		return
	}
	m.sessionsCreated.Inc()
}

// ObserveCompleted records a session entering a terminal state with the
// elapsed wall-clock time since creation. Only terminal statuses produce
// observations; other statuses are silently ignored to keep callers simple.
// Safe to call on a nil receiver.
func (m *SessionMetrics) ObserveCompleted(status enums.SessionStatus, d time.Duration) {
	if m == nil {
		return
	}
	switch status {
	case enums.SessionStatusFinished, enums.SessionStatusFailed, enums.SessionStatusStopped:
		m.sessionsCompleted.WithLabelValues(string(status)).Inc()
		m.sessionDuration.Observe(d.Seconds())
	}
}

// SetByStatus sets the current count of sessions in the given status.
// Safe to call on a nil receiver.
func (m *SessionMetrics) SetByStatus(status enums.SessionStatus, count float64) {
	if m == nil {
		return
	}
	m.sessionsByStatus.WithLabelValues(string(status)).Set(count)
}

// SetDockerdWorkers sets the count of DockerDs in the given state.
// state must be "registered" or "healthy". Safe to call on a nil receiver.
func (m *SessionMetrics) SetDockerdWorkers(state string, count float64) {
	if m == nil {
		return
	}
	m.dockerdWorkers.WithLabelValues(state).Set(count)
}

// SetDockerdSessions sets the number of non-terminal sessions assigned to dockerdID.
// Safe to call on a nil receiver.
func (m *SessionMetrics) SetDockerdSessions(dockerdID string, count float64) {
	if m == nil {
		return
	}
	m.dockerdSessions.WithLabelValues(dockerdID).Set(count)
}

// SessionsCreated exposes the counter for tests.
func (m *SessionMetrics) SessionsCreated() prometheus.Counter { return m.sessionsCreated }

// SessionsCompleted exposes the counter for tests.
func (m *SessionMetrics) SessionsCompleted() *prometheus.CounterVec { return m.sessionsCompleted }

// SessionsByStatus exposes the gauge for tests.
func (m *SessionMetrics) SessionsByStatus() *prometheus.GaugeVec { return m.sessionsByStatus }

// DockerdWorkers exposes the gauge for tests.
func (m *SessionMetrics) DockerdWorkers() *prometheus.GaugeVec { return m.dockerdWorkers }

// DockerdSessions exposes the gauge for tests.
func (m *SessionMetrics) DockerdSessions() *prometheus.GaugeVec { return m.dockerdSessions }
