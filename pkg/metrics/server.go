package metrics

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go.uber.org/zap"
)

// Server is a self-contained Prometheus metrics HTTP server.
// It owns its own prometheus.Registry; prometheus.DefaultRegisterer is never touched.
type Server struct {
	addr     string
	listener net.Listener
	registry *prometheus.Registry
	logr     *zap.Logger
}

// NewServer constructs a Server bound to addr (host:port).
// The server is not started until Serve is called.
func NewServer(addr string, logr *zap.Logger) *Server {
	return &Server{
		addr:     addr,
		registry: prometheus.NewRegistry(),
		logr:     logr,
	}
}

// Registerer returns the registerer for this server. Pass to component
// metric struct constructors. The underlying registry is intentionally
// not exposed so callers cannot enumerate other components' metrics.
func (s *Server) Registerer() prometheus.Registerer {
	return s.registry
}

// Addr returns the actual listening address. After Serve has started,
// this resolves an addr of "host:0" to the OS-assigned port.
func (s *Server) Addr() string {
	if s.listener != nil {
		return s.listener.Addr().String()
	}
	return s.addr
}

// Serve binds the listener, runs the HTTP server, and returns when ctx is
// cancelled or the server fails. Shutdown is graceful with a 5s timeout.
func (s *Server) Serve(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("metrics listen: %w", err)
	}
	s.listener = ln

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(s.registry, promhttp.HandlerOpts{
		Registry: s.registry,
	}))

	httpSrv := &http.Server{Handler: mux}

	errCh := make(chan error, 1)
	go func() {
		s.logr.Info("metrics server started", zap.String("address", ln.Addr().String()))
		errCh <- httpSrv.Serve(ln)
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
