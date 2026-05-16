package metrics_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/amirhnajafiz/bedrock-api/pkg/metrics"

	"go.uber.org/zap"
)

func TestServerExposesMetrics(t *testing.T) {
	srv := metrics.NewServer("127.0.0.1:0", zap.NewNop())
	metrics.RegisterRuntime(srv.Registerer())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ctx) }()

	// give the listener a moment to bind
	time.Sleep(100 * time.Millisecond)

	resp, err := http.Get("http://" + srv.Addr() + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "go_goroutines") {
		t.Errorf("expected go_goroutines metric in output, got:\n%s", string(body))
	}

	cancel()
	if err := <-errCh; err != nil && err != context.Canceled && err != http.ErrServerClosed {
		t.Errorf("Serve returned unexpected error: %v", err)
	}
}

func TestRegistererIsIsolated(t *testing.T) {
	a := metrics.NewServer("127.0.0.1:0", zap.NewNop())
	b := metrics.NewServer("127.0.0.1:0", zap.NewNop())

	// Registering the same collector name into two different servers must not panic
	// because each server owns its own registry.
	metrics.RegisterRuntime(a.Registerer())
	metrics.RegisterRuntime(b.Registerer())
}
