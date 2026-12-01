package cache

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBasicSetGet(t *testing.T) {
	c := New[string, int]()
	defer c.Close()

	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)

	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Errorf("Get(a) = %v, %v; want 1, true", v, ok)
	}
	if v, ok := c.Get("b"); !ok || v != 2 {
		t.Errorf("Get(b) = %v, %v; want 2, true", v, ok)
	}
	if _, ok := c.Get("missing"); ok {
		t.Error("Get(missing) should return false")
	}
}

func TestOverwriteValue(t *testing.T) {
	c := New[string, string]()
	defer c.Close()

	c.Set("key", "v1")
	c.Set("key", "v2")

	if v, ok := c.Get("key"); !ok || v != "v2" {
		t.Errorf("Get(key) = %v, %v; want v2, true", v, ok)
	}
	if c.Count() != 1 {
		t.Errorf("Count() = %d; want 1", c.Count())
	}
}

func TestDelete(t *testing.T) {
	c := New[string, int]()
	defer c.Close()

	c.Set("a", 1)
	if !c.Delete("a") {
		t.Error("Delete(a) should return true")
	}
	if c.Delete("a") {
		t.Error("Delete(a) second time should return false")
	}
	if _, ok := c.Get("a"); ok {
		t.Error("Get(a) after delete should return false")
	}
}

func TestHas(t *testing.T) {
	c := New[string, int]()
	defer c.Close()

	c.Set("exist", 42)

	if !c.Has("exist") {
		t.Error("Has(exist) should be true")
	}
	if c.Has("nope") {
		t.Error("Has(nope) should be false")
	}
}

func TestTTLExpiration(t *testing.T) {
	c := New[string, int](
		WithTTL[string, int](50*time.Millisecond),
		WithCleanupInterval[string, int](20*time.Millisecond),
	)
	defer c.Close()

	c.Set("temp", 99)
	if v, ok := c.Get("temp"); !ok || v != 99 {
		t.Fatalf("Get(temp) = %v, %v; want 99, true before expiry", v, ok)
	}

	time.Sleep(100 * time.Millisecond)

	if _, ok := c.Get("temp"); ok {
		t.Error("Get(temp) should return false after TTL expired")
	}
}

func TestSetWithTTL(t *testing.T) {
	c := New[string, int]()
	defer c.Close()

	c.SetWithTTL("short", 1, 50*time.Millisecond)
	c.Set("forever", 2)

	time.Sleep(100 * time.Millisecond)

	if _, ok := c.Get("short"); ok {
		t.Error("short should have expired")
	}
	if v, ok := c.Get("forever"); !ok || v != 2 {
		t.Error("forever should still be present")
	}
}

func TestGetOrSet(t *testing.T) {
	c := New[string, int]()
	defer c.Close()

	calls := 0
	loader := func() int {
		calls++
		return 42
	}

	v := c.GetOrSet("key", loader)
	if v != 42 || calls != 1 {
		t.Errorf("First GetOrSet: v=%d, calls=%d", v, calls)
	}

	v = c.GetOrSet("key", loader)
	if v != 42 || calls != 1 {
		t.Errorf("Second GetOrSet should use cache: v=%d, calls=%d", v, calls)
	}
}

func TestLRUEviction(t *testing.T) {
	c := New[string, int](
		WithMaxSize[string, int](4),
		WithShards[string, int](1),
		WithPolicy[string, int](LRU),
	)
	defer c.Close()

	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)
	c.Set("d", 4)

	c.Get("a")
	c.Set("e", 5)

	if _, ok := c.Get("b"); ok {
		t.Error("b should have been evicted (LRU)")
	}
	if _, ok := c.Get("a"); !ok {
		t.Error("a should still exist (recently accessed)")
	}
}

func TestLFUEviction(t *testing.T) {
	c := New[string, int](
		WithMaxSize[string, int](3),
		WithShards[string, int](1),
		WithPolicy[string, int](LFU),
	)
	defer c.Close()

	c.Set("popular", 1)
	c.Set("medium", 2)
	c.Set("rare", 3)

	for i := 0; i < 10; i++ {
		c.Get("popular")
	}
	for i := 0; i < 3; i++ {
		c.Get("medium")
	}

	c.Set("new", 4)

	if _, ok := c.Get("rare"); ok {
		t.Error("rare should have been evicted (LFU)")
	}
	if _, ok := c.Get("popular"); !ok {
		t.Error("popular should still exist (high frequency)")
	}
}

func TestCount(t *testing.T) {
	c := New[int, string]()
	defer c.Close()

	for i := 0; i < 100; i++ {
		c.Set(i, fmt.Sprintf("v%d", i))
	}
	if n := c.Count(); n != 100 {
		t.Errorf("Count() = %d; want 100", n)
	}

	c.Delete(0)
	c.Delete(50)
	if n := c.Count(); n != 98 {
		t.Errorf("Count() after delete = %d; want 98", n)
	}
}

func TestKeys(t *testing.T) {
	c := New[string, int]()
	defer c.Close()

	c.Set("x", 1)
	c.Set("y", 2)
	c.Set("z", 3)

	keys := c.Keys()
	if len(keys) != 3 {
		t.Errorf("Keys() len = %d; want 3", len(keys))
	}

	keyMap := make(map[string]bool)
	for _, k := range keys {
		keyMap[k] = true
	}
	for _, expected := range []string{"x", "y", "z"} {
		if !keyMap[expected] {
			t.Errorf("Keys() missing %q", expected)
		}
	}
}

func TestClear(t *testing.T) {
	c := New[string, int]()
	defer c.Close()

	for i := 0; i < 50; i++ {
		c.Set(fmt.Sprintf("k%d", i), i)
	}
	c.Clear()

	if n := c.Count(); n != 0 {
		t.Errorf("Count() after Clear = %d; want 0", n)
	}
}

func TestStats(t *testing.T) {
	c := New[string, int]()
	defer c.Close()

	c.Set("a", 1)
	c.Get("a")
	c.Get("a")
	c.Get("missing")

	s := c.Stats()
	if s.Hits != 2 {
		t.Errorf("Hits = %d; want 2", s.Hits)
	}
	if s.Misses != 1 {
		t.Errorf("Misses = %d; want 1", s.Misses)
	}
	if hr := s.HitRate(); hr < 0.66 || hr > 0.67 {
		t.Errorf("HitRate = %f; want ~0.666", hr)
	}
}

func TestConcurrentAccess(t *testing.T) {
	c := New[int, int](
		WithShards[int, int](16),
	)
	defer c.Close()

	const goroutines = 100
	const opsPerGoroutine = 1000

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < opsPerGoroutine; i++ {
				key := id*opsPerGoroutine + i
				c.Set(key, key*2)
				c.Get(key)
				if i%3 == 0 {
					c.Delete(key)
				}
			}
		}(g)
	}

	wg.Wait()

	t.Logf("Final count: %d", c.Count())
	s := c.Stats()
	t.Logf("Stats: hits=%d, misses=%d, hitRate=%.2f", s.Hits, s.Misses, s.HitRate())
}

func TestOnEvictCallback(t *testing.T) {
	var evicted atomic.Int32

	c := New[string, int](
		WithMaxSize[string, int](2),
		WithShards[string, int](1),
		WithPolicy[string, int](LRU),
		WithOnEvict[string, int](func(key string, value int, reason EvictReason) {
			evicted.Add(1)
		}),
	)
	defer c.Close()

	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)

	time.Sleep(50 * time.Millisecond)

	if n := evicted.Load(); n < 1 {
		t.Errorf("OnEvict called %d times; want >= 1", n)
	}
}

// ─── Benchmarks ───────────────────────────────────────────────────

func BenchmarkSet(b *testing.B) {
	c := New[int, int](WithShards[int, int](16))
	defer c.Close()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			c.Set(i, i)
			i++
		}
	})
}

func BenchmarkGet(b *testing.B) {
	c := New[int, int](WithShards[int, int](16))
	defer c.Close()

	for i := 0; i < 10000; i++ {
		c.Set(i, i)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			c.Get(i % 10000)
			i++
		}
	})
}

func BenchmarkSetGet_Mixed(b *testing.B) {
	c := New[int, int](WithShards[int, int](16))
	defer c.Close()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			if i%3 == 0 {
				c.Set(i, i)
			} else {
				c.Get(i % 1000)
			}
			i++
		}
	})
}

func BenchmarkGetWithTTL(b *testing.B) {
	c := New[int, int](
		WithShards[int, int](16),
		WithTTL[int, int](time.Minute),
	)
	defer c.Close()

	for i := 0; i < 10000; i++ {
		c.Set(i, i)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			c.Get(i % 10000)
			i++
		}
	})
}

func BenchmarkGetString(b *testing.B) {
	c := New[string, string](WithShards[string, string](16))
	defer c.Close()

	for i := 0; i < 10000; i++ {
		c.Set(fmt.Sprintf("key-%d", i), fmt.Sprintf("val-%d", i))
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			c.Get(fmt.Sprintf("key-%d", i%10000))
			i++
		}
	})
}

// ─── Edge Case Tests ──────────────────────────────────────────────

func TestIntegerKeys(t *testing.T) {
	c := New[int, string]()
	defer c.Close()

	c.Set(0, "zero")
	c.Set(-1, "neg")
	c.Set(999999, "big")

	if v, ok := c.Get(0); !ok || v != "zero" {
		t.Errorf("Get(0) failed")
	}
	if v, ok := c.Get(-1); !ok || v != "neg" {
		t.Errorf("Get(-1) failed")
	}
	if v, ok := c.Get(999999); !ok || v != "big" {
		t.Errorf("Get(999999) failed")
	}
}

func TestEmptyCacheOps(t *testing.T) {
	c := New[string, int]()
	defer c.Close()

	if _, ok := c.Get("x"); ok {
		t.Error("empty cache Get should return false")
	}
	if c.Delete("x") {
		t.Error("empty cache Delete should return false")
	}
	if c.Count() != 0 {
		t.Error("empty cache Count should be 0")
	}
	if len(c.Keys()) != 0 {
		t.Error("empty cache Keys should be empty")
	}
	s := c.Stats()
	if s.HitRate() != 0 {
		t.Error("empty cache HitRate should be 0")
	}
}

func TestDoubleClose(t *testing.T) {
	c := New[string, int]()
	c.Close()
	c.Close()
}

func TestZeroTTL(t *testing.T) {
	c := New[string, int](WithTTL[string, int](0))
	defer c.Close()

	c.Set("permanent", 42)
	time.Sleep(10 * time.Millisecond)

	if v, ok := c.Get("permanent"); !ok || v != 42 {
		t.Error("zero TTL means no expiration")
	}
}

func TestResetStats(t *testing.T) {
	c := New[string, int]()
	defer c.Close()

	c.Set("a", 1)
	c.Get("a")
	c.Get("miss")

	c.ResetStats()
	s := c.Stats()
	if s.Hits != 0 || s.Misses != 0 {
		t.Errorf("after ResetStats: hits=%d, misses=%d", s.Hits, s.Misses)
	}
}

func TestEvictionUnderConcurrency(t *testing.T) {
	c := New[int, int](
		WithMaxSize[int, int](100),
		WithShards[int, int](4),
		WithPolicy[int, int](LRU),
	)
	defer c.Close()

	var wg sync.WaitGroup
	wg.Add(10)
	for g := 0; g < 10; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				c.Set(id*1000+i, i)
			}
		}(g)
	}
	wg.Wait()

	if n := c.Count(); n > 100 {
		t.Errorf("Count() = %d; want <= 100 (eviction broken)", n)
	}
	t.Logf("Final count with eviction: %d", c.Count())
}

func TestStressLargeScale(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping large scale test in short mode")
	}

	c := New[int, int](
		WithShards[int, int](32),
		WithTTL[int, int](time.Second),
		WithCleanupInterval[int, int](100*time.Millisecond),
	)
	defer c.Close()

	const N = 100_000
	for i := 0; i < N; i++ {
		c.Set(i, i)
	}

	if n := c.Count(); n != N {
		t.Errorf("Count() after %d inserts = %d", N, n)
	}

	time.Sleep(1500 * time.Millisecond)

	if n := c.Count(); n > N/10 {
		t.Errorf("Count() after TTL should be near 0, got %d", n)
	}
}
