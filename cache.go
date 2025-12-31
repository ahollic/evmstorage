package storagescan

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// CachedStorageFunc wraps a GetValueStorageAtFunc with caching capabilities
type CachedStorageFunc struct {
	f            GetValueStorageAtFunc
	cache        map[common.Hash][]byte
	mu           sync.RWMutex
	hits         int64
	misses       int64
	maxCacheSize int
	ttl          time.Duration
	timestamps   map[common.Hash]time.Time
}

// NewCachedStorageFunc creates a new cached storage function
// maxCacheSize: maximum number of entries to cache (0 for unlimited)
// ttl: time-to-live for cache entries (0 for no expiration)
func NewCachedStorageFunc(f GetValueStorageAtFunc, maxCacheSize int, ttl time.Duration) *CachedStorageFunc {
	return &CachedStorageFunc{
		f:            f,
		cache:        make(map[common.Hash][]byte, maxCacheSize),
		maxCacheSize: maxCacheSize,
		ttl:          ttl,
		timestamps:   make(map[common.Hash]time.Time),
	}
}

// Get retrieves the storage value at the given slot, using cache when available
func (c *CachedStorageFunc) Get(slot common.Hash) ([]byte, error) {
	// Fast path: read lock for cache hit check
	c.mu.RLock()
	if value, ok := c.cache[slot]; ok {
		// Check TTL if configured
		if c.ttl > 0 {
			if timestamp, ok := c.timestamps[slot]; ok {
				if time.Since(timestamp) > c.ttl {
					// Cache entry expired
					c.mu.RUnlock()
					return c.getAndCache(slot)
				}
			}
		}
		c.mu.RUnlock()
		atomic.AddInt64(&c.hits, 1)
		return value, nil
	}
	c.mu.RUnlock()

	// Cache miss - get value and cache it
	return c.getAndCache(slot)
}

// getAndCache retrieves the value and stores it in cache
func (c *CachedStorageFunc) getAndCache(slot common.Hash) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Double-check in case another goroutine already cached it
	if value, ok := c.cache[slot]; ok {
		if c.ttl > 0 {
			if timestamp, ok := c.timestamps[slot]; ok {
				if time.Since(timestamp) <= c.ttl {
					atomic.AddInt64(&c.hits, 1)
					return value, nil
				}
			}
		}
		atomic.AddInt64(&c.hits, 1)
		return value, nil
	}

	atomic.AddInt64(&c.misses, 1)
	value, err := c.f(slot)
	if err != nil {
		return nil, err
	}

	// Check cache size limit
	if c.maxCacheSize > 0 && len(c.cache) >= c.maxCacheSize {
		c.evictLRU()
	}

	c.cache[slot] = value
	if c.ttl > 0 {
		c.timestamps[slot] = time.Now()
	}

	return value, nil
}

// evictLRU evicts the least recently used entry (simple FIFO for now)
// In production, consider using a proper LRU implementation
func (c *CachedStorageFunc) evictLRU() {
	// Simple eviction: remove first entry
	// For a proper LRU, use github.com/hashicorp/golang-lru
	for slot := range c.cache {
		delete(c.cache, slot)
		delete(c.timestamps, slot)
		break
	}
}

// Stats returns cache statistics
func (c *CachedStorageFunc) Stats() (hits, misses int64) {
	return atomic.LoadInt64(&c.hits), atomic.LoadInt64(&c.misses)
}

// HitRate returns the cache hit rate as a percentage
func (c *CachedStorageFunc) HitRate() float64 {
	hits, misses := c.Stats()
	total := hits + misses
	if total == 0 {
		return 0
	}
	return float64(hits) / float64(total) * 100
}

// Size returns the current cache size
func (c *CachedStorageFunc) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.cache)
}

// Clear clears all cached entries
func (c *CachedStorageFunc) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[common.Hash][]byte, c.maxCacheSize)
	c.timestamps = make(map[common.Hash]time.Time)
	atomic.StoreInt64(&c.hits, 0)
	atomic.StoreInt64(&c.misses, 0)
}

// Delete removes a specific entry from cache
func (c *CachedStorageFunc) Delete(slot common.Hash) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.cache, slot)
	delete(c.timestamps, slot)
}

// WarmUp pre-loads the cache with the given slots
func (c *CachedStorageFunc) WarmUp(ctx context.Context, slots []common.Hash) error {
	for _, slot := range slots {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		_, err := c.Get(slot)
		if err != nil {
			return err
		}
	}
	return nil
}

// CachedStorageAtFunc is a function type that matches the CachedStorageFunc.Get signature
type CachedStorageAtFunc func(slot common.Hash) ([]byte, error)

// GetCachedStorageAtFunc returns the cached function as a GetValueStorageAtFunc
func (c *CachedStorageFunc) GetCachedStorageAtFunc() GetValueStorageAtFunc {
	return c.Get
}

// CachedContract wraps a Contract with caching enabled
type CachedContract struct {
	*Contract
	cache *CachedStorageFunc
}

// NewCachedContract creates a new contract with caching enabled
func NewCachedContract(contract *Contract, maxCacheSize int, ttl time.Duration) *CachedContract {
	cacheFunc := NewCachedStorageFunc(contract.GetStorageAt, maxCacheSize, ttl)
	return &CachedContract{
		Contract: contract,
		cache:    cacheFunc,
	}
}

// GetVariableValue retrieves a variable value using caching
func (cc *CachedContract) GetVariableValue(name string) (interface{}, error) {
	cc.Contract.varsMu.RLock()
	defer cc.Contract.varsMu.RUnlock()

	v, ok := cc.Contract.Variables[name]
	if !ok {
		return nil, fmt.Errorf("variable %q not found", name)
	}
	return v.Value(cc.cache.Get)
}

// GetVariableValueCached retrieves a variable with explicit caching
func (cc *CachedContract) GetVariableValueCached(ctx context.Context, name string) (interface{}, error) {
	cc.Contract.varsMu.RLock()
	defer cc.Contract.varsMu.RUnlock()

	v, ok := cc.Contract.Variables[name]
	if !ok {
		return nil, fmt.Errorf("variable %q not found", name)
	}
	return v.Value(func(slot common.Hash) ([]byte, error) {
		return cc.cache.Get(slot)
	})
}

// CacheStats returns the cache statistics
func (cc *CachedContract) CacheStats() (hits, misses int64, hitRate float64) {
	hits, misses = cc.cache.Stats()
	return hits, misses, cc.cache.HitRate()
}

// ClearCache clears the contract's cache
func (cc *CachedContract) ClearCache() {
	cc.cache.Clear()
}

// CacheSize returns the current cache size
func (cc *CachedContract) CacheSize() int {
	return cc.cache.Size()
}
