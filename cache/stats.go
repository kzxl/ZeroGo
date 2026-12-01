package cache

import "sync/atomic"

// Stats holds cache statistics.
type Stats struct {
	Hits       int64 `json:"hits"`
	Misses     int64 `json:"misses"`
	Evictions  int64 `json:"evictions"`
	EntryCount int64 `json:"entry_count"`
}

// HitRate returns the cache hit rate as a ratio (0.0 - 1.0).
func (s Stats) HitRate() float64 {
	total := s.Hits + s.Misses
	if total == 0 {
		return 0
	}
	return float64(s.Hits) / float64(total)
}

// statsCollector aggregates stats across all shards.
type statsCollector[K comparable, V any] struct {
	shards  []*shard[K, V]
	sets    atomic.Int64
	deletes atomic.Int64
}

func newStatsCollector[K comparable, V any](shards []*shard[K, V]) *statsCollector[K, V] {
	return &statsCollector[K, V]{shards: shards}
}

// Snapshot returns a point-in-time Stats snapshot.
func (sc *statsCollector[K, V]) Snapshot() Stats {
	var hits, misses, evictions, count int64
	for _, s := range sc.shards {
		hits += s.hits.Load()
		misses += s.misses.Load()
		evictions += s.evicts.Load()
		count += int64(s.count())
	}
	return Stats{
		Hits:       hits,
		Misses:     misses,
		Evictions:  evictions,
		EntryCount: count,
	}
}

// Reset clears all stats counters.
func (sc *statsCollector[K, V]) Reset() {
	for _, s := range sc.shards {
		s.hits.Store(0)
		s.misses.Store(0)
		s.evicts.Store(0)
	}
	sc.sets.Store(0)
	sc.deletes.Store(0)
}
