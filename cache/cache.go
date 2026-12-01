package cache

import (
	"sync/atomic"
	"time"
)

// Cache is a high-performance, thread-safe in-memory cache with sharding,
// TTL support, and configurable eviction policies (LRU/LFU).
type Cache[K comparable, V any] struct {
	shards     []*shard[K, V]
	shardCount int
	shardMask  uint64
	cfg        *config[K, V]
	stats      *statsCollector[K, V]
	closed     atomic.Bool
	stopClean  chan struct{}
}

// New creates a new Cache with the given options.
func New[K comparable, V any](opts ...Option[K, V]) *Cache[K, V] {
	cfg := defaultConfig[K, V]()
	for _, opt := range opts {
		opt(cfg)
	}

	shardCount := nextPowerOf2(cfg.shardCount)
	perShardMax := 0
	if cfg.maxSize > 0 {
		perShardMax = cfg.maxSize / shardCount
		if perShardMax == 0 {
			perShardMax = 1
		}
	}

	shards := make([]*shard[K, V], shardCount)
	for i := range shards {
		shards[i] = newShard[K, V](perShardMax, cfg.policy, cfg.onEvict)
	}

	c := &Cache[K, V]{
		shards:     shards,
		shardCount: shardCount,
		shardMask:  uint64(shardCount - 1),
		cfg:        cfg,
		stats:      newStatsCollector(shards),
		stopClean:  make(chan struct{}),
	}

	if cfg.defaultTTL > 0 || cfg.cleanupInterval > 0 {
		go c.cleanupLoop()
	}

	return c
}

// Set adds or updates an entry with the default TTL.
func (c *Cache[K, V]) Set(key K, value V) {
	c.SetWithTTL(key, value, c.cfg.defaultTTL)
}

// SetWithTTL adds or updates an entry with a specific TTL.
// A TTL of 0 means no expiration.
func (c *Cache[K, V]) SetWithTTL(key K, value V, ttl time.Duration) {
	s := c.getShard(key)
	s.set(key, value, ttl)
	c.stats.sets.Add(1)
}

// Get retrieves a value by key. Returns (value, true) if found and not expired.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	return c.getShard(key).get(key)
}

// GetOrSet returns the existing value for the key if present.
// Otherwise, it sets the value returned by the loader function and returns it.
func (c *Cache[K, V]) GetOrSet(key K, loader func() V) V {
	if v, ok := c.Get(key); ok {
		return v
	}
	v := loader()
	c.Set(key, v)
	return v
}

// Delete removes an entry by key. Returns true if the key existed.
func (c *Cache[K, V]) Delete(key K) bool {
	ok := c.getShard(key).delete(key)
	if ok {
		c.stats.deletes.Add(1)
	}
	return ok
}

// Has checks if a key exists and is not expired.
func (c *Cache[K, V]) Has(key K) bool {
	_, ok := c.Get(key)
	return ok
}

// Count returns the total number of entries across all shards.
func (c *Cache[K, V]) Count() int {
	total := 0
	for _, s := range c.shards {
		total += s.count()
	}
	return total
}

// Keys returns all non-expired keys.
func (c *Cache[K, V]) Keys() []K {
	var keys []K
	for _, s := range c.shards {
		keys = append(keys, s.keys()...)
	}
	return keys
}

// Clear removes all entries from the cache.
func (c *Cache[K, V]) Clear() {
	for _, s := range c.shards {
		s.clear()
	}
}

// Stats returns a snapshot of cache statistics.
func (c *Cache[K, V]) Stats() Stats {
	return c.stats.Snapshot()
}

// ResetStats resets all statistics counters.
func (c *Cache[K, V]) ResetStats() {
	c.stats.Reset()
}

// Close stops the background cleanup goroutine and releases resources.
func (c *Cache[K, V]) Close() {
	if c.closed.CompareAndSwap(false, true) {
		close(c.stopClean)
	}
}

func (c *Cache[K, V]) getShard(key K) *shard[K, V] {
	idx := hashKey(key) & c.shardMask
	return c.shards[idx]
}

func (c *Cache[K, V]) cleanupLoop() {
	ticker := time.NewTicker(c.cfg.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			for _, s := range c.shards {
				s.cleanup()
			}
		case <-c.stopClean:
			return
		}
	}
}
