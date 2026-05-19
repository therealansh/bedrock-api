package httpmetrics_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/amirhnajafiz/bedrock-api/internal/metrics/httpmetrics"

	"github.com/labstack/echo/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func setup(t *testing.T) (*httpmetrics.HTTPMetrics, *echo.Echo) {
	t.Helper()
	reg := prometheus.NewRegistry()
	m := httpmetrics.New(reg)

	e := echo.New()
	e.Use(m.Middleware())
	e.GET("/api/sessions/:id", func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	e.POST("/api/sessions/:id", func(c *echo.Context) error {
		return c.String(http.StatusInternalServerError, "boom")
	})
	return m, e
}

func TestMiddlewareCountsRequestsByRouteAndStatusClass(t *testing.T) {
	m, e := setup(t)

	req := httptest.NewRequest(http.MethodGet, "/api/sessions/abc-123", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	got := testutil.ToFloat64(m.RequestsTotal().WithLabelValues(http.MethodGet, "/api/sessions/:id", "2xx"))
	if got != 1 {
		t.Errorf("requests_total{GET,/api/sessions/:id,2xx} = %v, want 1", got)
	}
}

func TestMiddlewareBucketsStatusClasses(t *testing.T) {
	m, e := setup(t)

	req := httptest.NewRequest(http.MethodPost, "/api/sessions/x", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	got := testutil.ToFloat64(m.RequestsTotal().WithLabelValues(http.MethodPost, "/api/sessions/:id", "5xx"))
	if got != 1 {
		t.Errorf("requests_total{POST,/api/sessions/:id,5xx} = %v, want 1", got)
	}
}

func TestMiddlewareUsesRouteTemplateNotRawPath(t *testing.T) {
	m, e := setup(t)

	for _, id := range []string{"abc", "def", "ghi"} {
		req := httptest.NewRequest(http.MethodGet, "/api/sessions/"+id, nil)
		e.ServeHTTP(httptest.NewRecorder(), req)
	}

	// All three should collapse into the same label set.
	got := testutil.ToFloat64(m.RequestsTotal().WithLabelValues(http.MethodGet, "/api/sessions/:id", "2xx"))
	if got != 3 {
		t.Errorf("requests_total = %v, want 3 (one label set, not three)", got)
	}
}

func TestMiddlewareBucketsUnknownRoutes(t *testing.T) {
	m, e := setup(t)

	req := httptest.NewRequest(http.MethodGet, "/does/not/exist", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	got := testutil.ToFloat64(m.RequestsTotal().WithLabelValues(http.MethodGet, "unknown", "4xx"))
	if got != 1 {
		t.Errorf("requests_total{unknown,4xx} = %v, want 1", got)
	}
}

func TestMiddlewareIsNilSafe(t *testing.T) {
	var m *httpmetrics.HTTPMetrics
	mw := m.Middleware()

	e := echo.New()
	e.Use(mw)
	e.GET("/x", func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}
