package zmqmetrics

import (
	"github.com/amirhnajafiz/bedrock-api/pkg/enums"

	"github.com/prometheus/client_golang/prometheus"
)

// ZMQMetrics records counters for messages flowing through the ZMQ server.
type ZMQMetrics struct {
	messagesTotal *prometheus.CounterVec
	errorsTotal   *prometheus.CounterVec
}

// New constructs and registers ZMQMetrics. The `kind` label values are drawn
// from the bounded enums.EventType enum defined in pkg/enums/events.go, so
// cardinality is fixed at compile time.
func New(reg prometheus.Registerer) *ZMQMetrics {
	m := &ZMQMetrics{
		messagesTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "zmq_messages_total",
			Help:      "Total ZMQ messages, by direction (in/out) and event kind.",
		}, []string{"direction", "kind"}),
		errorsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "bedrock",
			Subsystem: "api",
			Name:      "zmq_errors_total",
			Help:      "Total ZMQ errors, by direction (in/out).",
		}, []string{"direction"}),
	}
	reg.MustRegister(m.messagesTotal, m.errorsTotal)
	return m
}

// IncMessage records one message of the given kind in the given direction.
// direction must be "in" or "out". Safe to call on a nil receiver.
func (m *ZMQMetrics) IncMessage(direction string, kind enums.EventType) {
	if m == nil {
		return
	}
	m.messagesTotal.WithLabelValues(direction, string(kind)).Inc()
}

// IncError records one error in the given direction. Safe to call on a nil receiver.
func (m *ZMQMetrics) IncError(direction string) {
	if m == nil {
		return
	}
	m.errorsTotal.WithLabelValues(direction).Inc()
}

// MessagesTotal exposes the counter for tests.
func (m *ZMQMetrics) MessagesTotal() *prometheus.CounterVec { return m.messagesTotal }

// ErrorsTotal exposes the counter for tests.
func (m *ZMQMetrics) ErrorsTotal() *prometheus.CounterVec { return m.errorsTotal }
