/*
Package cache provides a high-performance, thread-safe in-memory cache
with sharding, per-key TTL, and configurable eviction policies (LRU/LFU).

# Architecture

Cache partitions data across multiple shards (default 16), each with its
own RWMutex. This minimizes lock contention under high concurrency. Keys are
distributed using maphash with type-optimized hashing for string and integer
keys (zero allocations on the hot path).

# Quick Start

	c := cache.New[string, int](
	    cache.WithTTL[string, int](5 * time.Minute),
	    cache.WithMaxSize[string, int](10000),
	    cache.WithPolicy[string, int](cache.LRU),
	)
	defer c.Close()

	c.Set("counter", 42)
	if val, ok := c.Get("counter"); ok {
	    fmt.Println(val) // 42
	}

	user := c.GetOrSet("user:1", func() int {
	    return fetchFromDB()
	})
*/
package cache
