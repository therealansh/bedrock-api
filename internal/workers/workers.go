package workers

import (
	"context"
	"time"

	"github.com/amirhnajafiz/bedrock-api/internal/components/sessions"
	"github.com/amirhnajafiz/bedrock-api/internal/metrics/workermetrics"
	"github.com/amirhnajafiz/bedrock-api/internal/scheduler"
	"github.com/amirhnajafiz/bedrock-api/internal/storage"
	"github.com/amirhnajafiz/bedrock-api/pkg/enums"

	"go.uber.org/zap"
)

// WorkerCheckExpiredSessions continuously checks for expired sessions in the session store and removes them at regular intervals.
func WorkerCheckExpiredSessions(ctx context.Context, logr *zap.Logger, interval time.Duration, m *workermetrics.WorkerMetrics) {
	const workerName = "expired_sessions"
	ss := sessions.NewSessionStore(storage.NewGoCache())

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	logr.Info("worker started", zap.Duration("interval", interval))

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			tickStart := time.Now()
			timeSnapshot := tickStart

			records, err := ss.ListSessions()
			if err != nil {
				logr.Error("failed to list sessions", zap.Error(err))
				if m != nil {
					m.IncError(workerName)
					m.ObserveTick(workerName, time.Since(tickStart))
				}
				continue
			}

			for _, session := range records {
				if session.Status != enums.SessionStatusRunning {
					continue
				}
				if session.CreatedAt.Add(session.Spec.TTL).Before(timeSnapshot) {
					session.Status = enums.SessionStatusStopped
					logr.Debug("session expired", zap.String("session_id", session.Id))
					if err := ss.SaveSession(session); err != nil {
						logr.Error("failed to update session", zap.Error(err))
						if m != nil {
							m.IncError(workerName)
						}
					}
				}
			}

			if m != nil {
				m.ObserveTick(workerName, time.Since(tickStart))
			}
		}
	}
}

// WorkerDockerDHealthCheck continuously checks the health status of Docker daemons.
func WorkerDockerDHealthCheck(ctx context.Context, input chan string, logr *zap.Logger, interval time.Duration, m *workermetrics.WorkerMetrics) {
	const workerName = "dockerd_health"
	sched := scheduler.NewRoundRobin()
	healthMap := make(map[string]time.Time)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	logr.Info("worker started", zap.Duration("interval", interval))

	for {
		select {
		case <-ctx.Done():
			return
		case dockerd := <-input:
			healthMap[dockerd] = time.Now()
			sched.Append(dockerd)
			logr.Debug("dockerd append", zap.String("dockerd_id", dockerd))
		case <-ticker.C:
			tickStart := time.Now()
			timeSnapshot := tickStart

			for dockerd, lastUpdated := range healthMap {
				if timeSnapshot.Sub(lastUpdated) > interval {
					logr.Warn("removing stale Docker daemon from health map", zap.String("dockerd", dockerd))
					delete(healthMap, dockerd)
					sched.Drop(dockerd)
				}
			}

			if m != nil {
				m.ObserveTick(workerName, time.Since(tickStart))
			}
		}
	}
}

// WorkerRemoveFinishedSessions checks for finished sessions and marks them as deleted.
func WorkerRemoveFinishedSessions(ctx context.Context, logr *zap.Logger, interval time.Duration, m *workermetrics.WorkerMetrics) {
	const workerName = "cleanup"
	ss := sessions.NewSessionStore(storage.NewGoCache())
	finishedSessions := make(map[string]int)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	logr.Info("worker started", zap.Duration("interval", interval))

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			tickStart := time.Now()

			records, err := ss.ListSessions()
			if err != nil {
				logr.Error("failed to list sessions", zap.Error(err))
				if m != nil {
					m.IncError(workerName)
					m.ObserveTick(workerName, time.Since(tickStart))
				}
				continue
			}

			for _, session := range records {
				if session.DeletedAt != nil {
					continue
				}
				if session.Status == enums.SessionStatusFinished || session.Status == enums.SessionStatusFailed {
					finishedSessions[session.Id]++
					if finishedSessions[session.Id] >= 2 {
						tmp := time.Now()
						session.DeletedAt = &tmp
						logr.Debug("marking session as deleted", zap.String("session_id", session.Id))
						if err := ss.SaveSession(session); err != nil {
							logr.Error("failed to update session", zap.Error(err))
							if m != nil {
								m.IncError(workerName)
							}
						}
					}
				}
			}

			if m != nil {
				m.ObserveTick(workerName, time.Since(tickStart))
			}
		}
	}
}
