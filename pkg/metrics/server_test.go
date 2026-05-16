package metrics_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/amirhnajafiz/bedrock-api/pkg/metrics"

	"go.uber.org/zap"
)

func TestServerExposesMetrics(t *testing.T) {
	srv, err := metrics.NewServer("127.0.0.1:0", zap.NewNop())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	metrics.RegisterRuntime(srv.Registerer())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ctx) }()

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
	if err := <-errCh; err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, http.ErrServerClosed) {
		t.Errorf("Serve returned unexpected error: %v", err)
	}
}

func TestRegistererIsIsolated(t *testing.T) {
	a, err := metrics.NewServer("127.0.0.1:0", zap.NewNop())
	if err != nil {
		t.Fatalf("NewServer a: %v", err)
	}
	b, err := metrics.NewServer("127.0.0.1:0", zap.NewNop())
	if err != nil {
		t.Fatalf("NewServer b: %v", err)
	}

	// Registering the same collector name into two different servers must not panic
	// because each server owns its own registry.
	metrics.RegisterRuntime(a.Registerer())
	metrics.RegisterRuntime(b.Registerer())
}

func TestServeTwiceReturnsError(t *testing.T) {
	srv, err := metrics.NewServer("127.0.0.1:0", zap.NewNop())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// First Serve runs until ctx cancel.
	firstDone := make(chan error, 1)
	go func() { firstDone <- srv.Serve(ctx) }()

	// Wait until the first Serve has consumed the once.Do and the HTTP server
	// is actually accepting connections. A successful GET /metrics is our
	// synchronization signal — it can only succeed once the goroutine inside
	// the first Serve call is running httpSrv.Serve(s.listener).
	url := "http://" + srv.Addr() + "/metrics"
	var ready bool
	for i := 0; i < 200; i++ {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			ready = true
			break
		}
	}
	if !ready {
		t.Fatalf("first Serve never started accepting connections")
	}

	// A second Serve call must return ErrAlreadyServed without disturbing the first.
	if secondErr := srv.Serve(ctx); !errors.Is(secondErr, metrics.ErrAlreadyServed) {
		t.Errorf("second Serve returned %v, want ErrAlreadyServed", secondErr)
	}

	cancel()
	<-firstDone
}
