package cache

import "time"

// EvictionPolicy determines how entries are evicted when cache is full.
type EvictionPolicy int

const (
	// LRU evicts the least recently used entry.
	LRU EvictionPolicy = iota
	// LFU evicts the least frequently used entry.
	LFU
)

// OnEvictFunc is called when an entry is evicted from the cache.
type OnEvictFunc[K comparable, V any] func(key K, value V, reason EvictReason)

// EvictReason describes why an entry was evicted.
type EvictReason int

const (
	// Expired indicates the entry's TTL has elapsed.
	Expired EvictReason = iota
	// CapacityFull indicates the cache reached max size.
	CapacityFull
	// Deleted indicates the entry was explicitly deleted.
	Deleted
)

func (r EvictReason) String() string {
	switch r {
	case Expired:
		return "expired"
	case CapacityFull:
		return "capacity_full"
	case Deleted:
		return "deleted"
	default:
		return "unknown"
	}
}

// Option configures the cache.
type Option[K comparable, V any] func(*config[K, V])

// config holds the cache configuration.
type config[K comparable, V any] struct {
	maxSize         int
	shardCount      int
	defaultTTL      time.Duration
	cleanupInterval time.Duration
	policy          EvictionPolicy
	onEvict         OnEvictFunc[K, V]
}

func defaultConfig[K comparable, V any]() *config[K, V] {
	return &config[K, V]{
		maxSize:         0, // unlimited
		shardCount:      16,
		defaultTTL:      0, // no expiration
		cleanupInterval: time.Minute,
		policy:          LRU,
	}
}

// WithMaxSize sets the maximum number of entries in the cache.
// 0 = unlimited (only TTL-based eviction).
func WithMaxSize[K comparable, V any](n int) Option[K, V] {
	return func(c *config[K, V]) { c.maxSize = n }
}

// WithShards sets the number of shards (default: 16).
// More shards = less lock contention, more memory.
func WithShards[K comparable, V any](n int) Option[K, V] {
	return func(c *config[K, V]) {
		if n > 0 {
			c.shardCount = n
		}
	}
}

// WithTTL sets the default time-to-live for entries.
// 0 = no expiration.
func WithTTL[K comparable, V any](d time.Duration) Option[K, V] {
	return func(c *config[K, V]) { c.defaultTTL = d }
}

// WithCleanupInterval sets how often the background cleaner runs (default: 1 min).
func WithCleanupInterval[K comparable, V any](d time.Duration) Option[K, V] {
	return func(c *config[K, V]) {
		if d > 0 {
			c.cleanupInterval = d
		}
	}
}

// WithPolicy sets the eviction policy (LRU or LFU).
func WithPolicy[K comparable, V any](p EvictionPolicy) Option[K, V] {
	return func(c *config[K, V]) { c.policy = p }
}

// WithOnEvict sets a callback for when entries are evicted.
func WithOnEvict[K comparable, V any](fn OnEvictFunc[K, V]) Option[K, V] {
	return func(c *config[K, V]) { c.onEvict = fn }
}
