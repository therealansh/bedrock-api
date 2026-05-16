package metrics

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go.uber.org/zap"
)

// Server is a self-contained Prometheus metrics HTTP server.
// It owns its own prometheus.Registry; prometheus.DefaultRegisterer is never touched.
type Server struct {
	listener net.Listener
	registry *prometheus.Registry
	logr     *zap.Logger
	once     sync.Once
	served   bool
}

// NewServer binds a TCP listener on addr (host:port) and constructs a Server.
// The listener is bound synchronously so Addr() is meaningful immediately.
// The server is not started until Serve is called.
func NewServer(addr string, logr *zap.Logger) (*Server, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("metrics listen: %w", err)
	}
	return &Server{
		listener: ln,
		registry: prometheus.NewRegistry(),
		logr:     logr,
	}, nil
}

// Registerer returns the registerer for this server. Pass to component
// metric struct constructors. The underlying registry is intentionally
// not exposed so callers cannot enumerate other components' metrics.
func (s *Server) Registerer() prometheus.Registerer {
	return s.registry
}

// Addr returns the actual listening address.
func (s *Server) Addr() string {
	return s.listener.Addr().String()
}

// Serve runs the HTTP server and returns when ctx is cancelled or the server
// fails. Shutdown is graceful with a 5s timeout. Calling Serve more than once
// returns ErrAlreadyServed; the first call owns the listener.
func (s *Server) Serve(ctx context.Context) error {
	var ran bool
	s.once.Do(func() { ran = true; s.served = true })
	if !ran {
		return ErrAlreadyServed
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(s.registry, promhttp.HandlerOpts{
		Registry: s.registry,
	}))

	httpSrv := &http.Server{Handler: mux}

	errCh := make(chan error, 1)
	go func() {
		s.logr.Info("metrics server started", zap.String("address", s.listener.Addr().String()))
		errCh <- httpSrv.Serve(s.listener)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			s.logr.Warn("metrics server shutdown error", zap.Error(err))
		}
		return ctx.Err()
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// ErrAlreadyServed is returned by Serve when called more than once on the same Server.
var ErrAlreadyServed = errors.New("metrics: Serve called more than once")
