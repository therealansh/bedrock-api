package zmqmetrics_test

import (
	"testing"

	"github.com/amirhnajafiz/bedrock-api/internal/metrics/zmqmetrics"
	"github.com/amirhnajafiz/bedrock-api/pkg/enums"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestIncMessageCountsByDirectionAndKind(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := zmqmetrics.New(reg)

	m.IncMessage("in", enums.EventTypeSessionRunning)
	m.IncMessage("in", enums.EventTypeSessionRunning)
	m.IncMessage("out", enums.EventTypeSessionStart)

	if got := testutil.ToFloat64(m.MessagesTotal().WithLabelValues("in", string(enums.EventTypeSessionRunning))); got != 2 {
		t.Errorf("messages_total{in,session_running} = %v, want 2", got)
	}
	if got := testutil.ToFloat64(m.MessagesTotal().WithLabelValues("out", string(enums.EventTypeSessionStart))); got != 1 {
		t.Errorf("messages_total{out,session_start} = %v, want 1", got)
	}
}

func TestIncErrorCountsByDirection(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := zmqmetrics.New(reg)

	m.IncError("in")
	m.IncError("out")
	m.IncError("out")

	if got := testutil.ToFloat64(m.ErrorsTotal().WithLabelValues("out")); got != 2 {
		t.Errorf("errors_total{out} = %v, want 2", got)
	}
}

func TestMethodsAreNilSafe(t *testing.T) {
	// Calling IncMessage or IncError on a nil receiver must not panic.
	var m *zmqmetrics.ZMQMetrics
	m.IncMessage("in", enums.EventTypeSessionRunning)
	m.IncError("in")
}
