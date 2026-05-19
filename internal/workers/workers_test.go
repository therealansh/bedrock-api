package workers_test

import (
	"context"
	"testing"
	"time"

	"github.com/amirhnajafiz/bedrock-api/internal/components/sessions"
	"github.com/amirhnajafiz/bedrock-api/internal/logger"
	"github.com/amirhnajafiz/bedrock-api/internal/metrics/sessionmetrics"
	"github.com/amirhnajafiz/bedrock-api/internal/scheduler"
	"github.com/amirhnajafiz/bedrock-api/internal/storage"
	"github.com/amirhnajafiz/bedrock-api/internal/workers"
	"github.com/amirhnajafiz/bedrock-api/pkg/enums"
	"github.com/amirhnajafiz/bedrock-api/pkg/models"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestWorkerCheckExpiredSessions(t *testing.T) {
	// create a context
	ctx, cancel := context.WithCancel(context.Background())

	// create a new logger instance
	logr := logger.New("info")

	// create a session store and add some sessions with different TTLs
	ss := sessions.NewSessionStore(storage.NewGoCache())
	ss.SaveSession(&models.Session{
		Id:        "1",
		DockerDId: "d1",
		CreatedAt: time.Now(),
		Status:    enums.SessionStatusRunning,
		Spec: models.Spec{
			TTL: 2 * time.Second,
		},
	})

	// start the WorkerCheckExpiredSessions in a separate goroutine
	go workers.WorkerCheckExpiredSessions(ctx, logr.Named("session-worker"), 1*time.Second, nil, nil)

	// session must exist now
	if sess, err := ss.GetSession("1", "d1"); err != nil {
		t.Errorf("Expected session to exist, got error: %v", err)
	} else if sess.Status != enums.SessionStatusRunning {
		t.Errorf("Expected session status to be running, got: %v", sess.Status)
	}

	// wait for a short period to allow the worker to run
	time.Sleep(5 * time.Second)

	// session must not exist after TTL has expired
	if sess, err := ss.GetSession("1", "d1"); err != nil {
		t.Errorf("Expected session to exist, got error: %v", err)
	} else if sess.Status != enums.SessionStatusStopped {
		t.Errorf("Expected session status to be stopped, got: %v", sess.Status)
	}

	// cancel the context to stop the worker
	cancel()
}

// TestWorkerDockerDHealthCheck tests the WorkerDockerDHealthCheck function to ensure it correctly updates
// the scheduler with healthy Docker daemons and removes stale entries after the specified interval.
func TestWorkerDockerDHealthCheck(t *testing.T) {
	// create a context
	ctx, cancel := context.WithCancel(context.Background())

	// create a new logger instance
	logr := logger.New("info")

	// create a channel to simulate Docker daemon health updates
	input := make(chan string)

	// get a reference to the scheduler instance
	sc := scheduler.NewRoundRobin()

	// start the WorkerDockerDHealthCheck in a separate goroutine
	go workers.WorkerDockerDHealthCheck(ctx, input, logr.Named("dockerd-health"), 3*time.Second, nil, nil)

	// simulate sending health updates for Docker daemons
	input <- "dockerd1"
	input <- "dockerd2"

	time.Sleep(1 * time.Second)

	// check if the scheduler has the expected Docker daemons
	if !sc.Exists("dockerd1") {
		t.Errorf("Expected dockerd1 to be in the scheduler")
	}
	if !sc.Exists("dockerd2") {
		t.Errorf("Expected dockerd2 to be in the scheduler")
	}

	// wait for a short period to allow the worker to process the updates
	time.Sleep(5 * time.Second)

	// check if the scheduler has removed the stale Docker daemons
	if sc.Exists("dockerd1") {
		t.Errorf("Expected dockerd1 to be removed from the scheduler")
	}
	if sc.Exists("dockerd2") {
		t.Errorf("Expected dockerd2 to be removed from the scheduler")
	}

	// cancel the context to stop the worker
	cancel()
}

// TestWorkerRemoveFinishedSessions tests the WorkerRemoveFinishedSessions function
// to ensure it correctly marks finished sessions for deletion after the specified interval.
func TestWorkerRemoveFinishedSessions(t *testing.T) {
	// create a context
	ctx, cancel := context.WithCancel(context.Background())

	// create a new logger instance
	logr := logger.New("info")

	// create a session store and add some sessions with different statuses
	ss := sessions.NewSessionStore(storage.NewGoCache())
	ss.SaveSession(&models.Session{
		Id:        "1",
		DockerDId: "d1",
		CreatedAt: time.Now(),
		Status:    enums.SessionStatusFinished,
	})
	ss.SaveSession(&models.Session{
		Id:        "2",
		DockerDId: "d2",
		CreatedAt: time.Now(),
		Status:    enums.SessionStatusFailed,
	})

	// start the WorkerRemoveFinishedSessions in a separate goroutine
	go workers.WorkerRemoveFinishedSessions(ctx, logr.Named("remove-sessions"), 1*time.Second, nil)

	time.Sleep(5 * time.Second)

	// check if the sessions have been marked for deletion
	if sess, err := ss.GetSession("1", "d1"); err != nil {
		t.Errorf("Expected session to exist, got error: %v", err)
	} else if sess.DeletedAt == nil {
		t.Errorf("Expected session to be marked for deletion, but DeletedAt is nil")
	}

	if sess, err := ss.GetSession("2", "d2"); err != nil {
		t.Errorf("Expected session to exist, got error: %v", err)
	} else if sess.DeletedAt == nil {
		t.Errorf("Expected session to be marked for deletion, but DeletedAt is nil")
	}

	// cancel the context to stop the worker
	cancel()
}

func TestWorkerCheckExpiredSessionsReconcilesSessionMetrics(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logr := logger.New("info")

	reg := prometheus.NewRegistry()
	sm := sessionmetrics.New(reg)

	ss := sessions.NewSessionStore(storage.NewGoCache())
	_ = ss.SaveSession(&models.Session{
		Id:        "reconcile-a",
		DockerDId: "d1",
		CreatedAt: time.Now(),
		Status:    enums.SessionStatusRunning,
		Spec:      models.Spec{TTL: 10 * time.Minute},
	})
	_ = ss.SaveSession(&models.Session{
		Id:        "reconcile-b",
		DockerDId: "d1",
		CreatedAt: time.Now(),
		Status:    enums.SessionStatusRunning,
		Spec:      models.Spec{TTL: 10 * time.Minute},
	})

	go workers.WorkerCheckExpiredSessions(ctx, logr.Named("session-worker"), 500*time.Millisecond, nil, sm)

	// give the worker at least one full tick to reconcile
	time.Sleep(1500 * time.Millisecond)

	if got := testutil.ToFloat64(sm.SessionsByStatus().WithLabelValues("running")); got < 2 {
		t.Errorf("sessions_by_status{running} = %v, want >= 2", got)
	}
	if got := testutil.ToFloat64(sm.DockerdSessions().WithLabelValues("d1")); got < 2 {
		t.Errorf("dockerd_sessions{d1} = %v, want >= 2", got)
	}
}
