package cache

import (
	"container/list"
	"sync"
	"sync/atomic"
	"time"
)

// entry represents a single cache item within a shard.
type entry[K comparable, V any] struct {
	key       K
	value     V
	expiresAt int64 // unix nano; 0 = no expiration
	freq      atomic.Int64
	element   *list.Element // pointer into the LRU/LFU list
}

// isExpired checks if the entry has passed its TTL.
func (e *entry[K, V]) isExpired() bool {
	exp := e.expiresAt
	return exp > 0 && time.Now().UnixNano() > exp
}

// shard is a single partition of the cache, holding its own lock.
// Sharding reduces lock contention under high concurrency.
type shard[K comparable, V any] struct {
	mu      sync.RWMutex
	items   map[K]*entry[K, V]
	order   *list.List // LRU: front=newest, back=oldest / LFU: sorted
	maxSize int        // per-shard max (total / shardCount)
	policy  EvictionPolicy
	onEvict OnEvictFunc[K, V]

	hits   atomic.Int64
	misses atomic.Int64
	evicts atomic.Int64
}

func newShard[K comparable, V any](maxSize int, policy EvictionPolicy, onEvict OnEvictFunc[K, V]) *shard[K, V] {
	return &shard[K, V]{
		items:   make(map[K]*entry[K, V]),
		order:   list.New(),
		maxSize: maxSize,
		policy:  policy,
		onEvict: onEvict,
	}
}

// get retrieves an entry and updates its access metadata.
func (s *shard[K, V]) get(key K) (V, bool) {
	s.mu.RLock()
	e, ok := s.items[key]
	if !ok {
		s.mu.RUnlock()
		s.misses.Add(1)
		var zero V
		return zero, false
	}
	expired := e.isExpired()
	val := e.value
	s.mu.RUnlock()

	if expired {
		s.mu.Lock()
		if cur, exists := s.items[key]; exists && cur == e && cur.isExpired() {
			s.removeEntry(cur, Expired)
		}
		s.mu.Unlock()
		s.misses.Add(1)
		var zero V
		return zero, false
	}

	s.hits.Add(1)

	switch s.policy {
	case LRU:
		s.mu.Lock()
		if cur, exists := s.items[key]; exists && cur == e && cur.element != nil {
			s.order.MoveToFront(cur.element)
		}
		s.mu.Unlock()
	case LFU:
		e.freq.Add(1)
	}

	return val, true
}

// set adds or updates an entry.
func (s *shard[K, V]) set(key K, value V, ttl time.Duration) {
	var expiresAt int64
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl).UnixNano()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if e, ok := s.items[key]; ok {
		e.value = value
		e.expiresAt = expiresAt
		switch s.policy {
		case LRU:
			s.order.MoveToFront(e.element)
		case LFU:
			e.freq.Add(1)
		}
		return
	}

	if s.maxSize > 0 && len(s.items) >= s.maxSize {
		s.evict()
	}

	e := &entry[K, V]{
		key:       key,
		value:     value,
		expiresAt: expiresAt,
	}

	switch s.policy {
	case LRU:
		e.element = s.order.PushFront(e)
	case LFU:
		e.freq.Store(1)
		e.element = s.order.PushFront(e)
	}

	s.items[key] = e
}

// delete removes an entry by key.
func (s *shard[K, V]) delete(key K) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	e, ok := s.items[key]
	if !ok {
		return false
	}

	s.removeEntry(e, Deleted)
	return true
}

// evict removes the least valuable entry based on the eviction policy.
// Must be called with lock held.
func (s *shard[K, V]) evict() {
	if s.order.Len() == 0 {
		return
	}

	switch s.policy {
	case LRU:
		back := s.order.Back()
		if back != nil {
			e := back.Value.(*entry[K, V])
			s.removeEntry(e, CapacityFull)
		}

	case LFU:
		var minEntry *entry[K, V]
		var minFreq int64 = -1

		for elem := s.order.Back(); elem != nil; elem = elem.Prev() {
			e := elem.Value.(*entry[K, V])
			freq := e.freq.Load()
			if minFreq < 0 || freq < minFreq {
				minFreq = freq
				minEntry = e
			}
		}

		if minEntry != nil {
			s.removeEntry(minEntry, CapacityFull)
		}
	}
}

// removeEntry deletes an entry from the shard. Must be called with lock held.
func (s *shard[K, V]) removeEntry(e *entry[K, V], reason EvictReason) {
	delete(s.items, e.key)
	if e.element != nil {
		s.order.Remove(e.element)
		e.element = nil
	}
	s.evicts.Add(1)

	if s.onEvict != nil {
		go s.onEvict(e.key, e.value, reason)
	}
}

// cleanup removes all expired entries.
func (s *shard[K, V]) cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, e := range s.items {
		if e.isExpired() {
			s.removeEntry(e, Expired)
		}
	}
}

// count returns the number of entries in this shard.
func (s *shard[K, V]) count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items)
}

// clear removes all entries.
func (s *shard[K, V]) clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items = make(map[K]*entry[K, V])
	s.order.Init()
}

// keys returns all non-expired keys in this shard.
func (s *shard[K, V]) keys() []K {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]K, 0, len(s.items))
	for k, e := range s.items {
		if !e.isExpired() {
			result = append(result, k)
		}
	}
	return result
}
