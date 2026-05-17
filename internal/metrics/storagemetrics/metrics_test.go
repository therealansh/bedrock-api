package storagemetrics_test

import (
	"errors"
	"testing"

	"github.com/amirhnajafiz/bedrock-api/internal/metrics/storagemetrics"
	"github.com/amirhnajafiz/bedrock-api/internal/storage"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

// fakeKV is an in-memory KVStorage that lets us drive specific success / error
// branches deterministically.
type fakeKV struct {
	getErr error
}

func (f *fakeKV) Set(key string, value []byte) error     { return nil }
func (f *fakeKV) Get(key string) ([]byte, error)         { return nil, f.getErr }
func (f *fakeKV) Delete(key string) error                { return nil }
func (f *fakeKV) List(wildcard string) ([][]byte, error) { return nil, nil }

var _ storage.KVStorage = (*fakeKV)(nil)

func TestWrapCountsOpsByResult(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := storagemetrics.New(reg)

	kv := storagemetrics.Wrap(&fakeKV{}, m)

	_ = kv.Set("k", []byte("v"))
	_ = kv.Set("k", []byte("v"))
	_, _ = kv.Get("k")

	if got := testutil.ToFloat64(m.OpsTotal().WithLabelValues("set", "ok")); got != 2 {
		t.Errorf("ops_total{set,ok} = %v, want 2", got)
	}
	if got := testutil.ToFloat64(m.OpsTotal().WithLabelValues("get", "ok")); got != 1 {
		t.Errorf("ops_total{get,ok} = %v, want 1", got)
	}
}

func TestWrapCountsErrors(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := storagemetrics.New(reg)

	kv := storagemetrics.Wrap(&fakeKV{getErr: errors.New("boom")}, m)
	_, _ = kv.Get("k")

	if got := testutil.ToFloat64(m.OpsTotal().WithLabelValues("get", "err")); got != 1 {
		t.Errorf("ops_total{get,err} = %v, want 1", got)
	}
}

func TestWrapWithNilMetricsReturnsInner(t *testing.T) {
	inner := &fakeKV{}
	got := storagemetrics.Wrap(inner, nil)
	if got != storage.KVStorage(inner) {
		t.Errorf("Wrap(inner, nil) should return inner unchanged")
	}
}
