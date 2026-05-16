package metrics

// DefaultDurationBuckets are the Prometheus default histogram buckets for
// durations in seconds, suitable for HTTP request latencies and short
// internal operations. Defined as a shared preset so all components use
// the same buckets, which keeps recording-rule math consistent.
var DefaultDurationBuckets = []float64{
	0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10,
}
