package httpmetrics

import (
	"strconv"
	"time"

	"github.com/labstack/echo/v5"
)

// Middleware returns an Echo middleware that records the configured HTTP RED
// metrics for every request. Routes are reported using Echo's route template
// (c.Path()); unmatched requests are bucketed as route="unknown". Status codes
// are collapsed into status classes (2xx, 3xx, 4xx, 5xx) to keep label
// cardinality bounded.
//
// Safe to call on a nil receiver: returns a passthrough middleware that
// records no metrics, matching the nil-safety contract of the other
// internal/metrics packages.
func (m *HTTPMetrics) Middleware() echo.MiddlewareFunc {
	if m == nil {
		return func(next echo.HandlerFunc) echo.HandlerFunc {
			return next
		}
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			m.inFlight.Inc()
			defer m.inFlight.Dec()

			start := time.Now()
			err := next(c)
			elapsed := time.Since(start).Seconds()

			route := c.Path()
			if route == "" {
				route = "unknown"
			}

			method := c.Request().Method
			// ResolveResponseStatus accounts for handlers that returned an
			// error before writing a status (e.g. the default 404 path) by
			// consulting the error's StatusCode, matching what Echo's
			// HTTPErrorHandler is about to send to the wire.
			_, status := echo.ResolveResponseStatus(c.Response(), err)
			class := statusClass(status)

			m.requestsTotal.WithLabelValues(method, route, class).Inc()
			m.requestDuration.WithLabelValues(method, route, class).Observe(elapsed)

			return err
		}
	}
}

// statusClass returns "2xx" / "3xx" / "4xx" / "5xx" for a status code.
// Codes outside 100-599 are reported as their raw decimal form so that any
// unusual sentinel codes are still visible without inflating cardinality
// under normal operation.
func statusClass(status int) string {
	switch {
	case status >= 200 && status < 300:
		return "2xx"
	case status >= 300 && status < 400:
		return "3xx"
	case status >= 400 && status < 500:
		return "4xx"
	case status >= 500 && status < 600:
		return "5xx"
	default:
		return strconv.Itoa(status)
	}
}
