package storage

import (
	"sync"
	"time"

	"github.com/amirhnajafiz/bedrock-api/internal/storage/gocache"
)

var (
	// goCacheBackendInstance is a singleton instance of the go-cache backend for KVStorage.
	goCacheBackendInstance KVStorage
	glock                  sync.Mutex
	metricsDecorator       func(KVStorage) KVStorage
)

// KVStorage represents a key-value storage backend.
// All implementations must be safe for concurrent use.
type KVStorage interface {
	// Set stores value under key, overwriting any existing entry.
	Set(key string, value []byte) error
	// Get retrieves the value for key. Returns ErrNotFound when the key is absent.
	Get(key string) ([]byte, error)
	// Delete removes the entry for key. It is a no-op when the key does not exist.
	Delete(key string) error
	// List retrieves the values for keys matching wildcard.
	// When wildcard has no glob tokens, implementations may treat it as a prefix.
	List(wildcard string) ([][]byte, error)
}

// SetMetricsDecorator registers a decorator applied to the singleton the
// first time NewGoCache is called. It is a no-op once the singleton has been
// materialized, so callers must invoke this during process startup before any
// other code reaches NewGoCache. Passing nil clears the decorator.
func SetMetricsDecorator(d func(KVStorage) KVStorage) {
	glock.Lock()
	defer glock.Unlock()
	metricsDecorator = d
}

// NewGoCache returns a singleton instance of a KVStorage implementation using
// go-cache as the backend. If a metrics decorator has been registered via
// SetMetricsDecorator before this is first called, the singleton is wrapped
// with that decorator.
func NewGoCache() KVStorage {
	glock.Lock()
	defer glock.Unlock()

	if goCacheBackendInstance == nil {
		base := gocache.NewBackend(1 * time.Minute)
		if metricsDecorator != nil {
			goCacheBackendInstance = metricsDecorator(base)
		} else {
			goCacheBackendInstance = base
		}
	}

	return goCacheBackendInstance
}
