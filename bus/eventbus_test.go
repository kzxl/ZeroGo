package bus

import (
	"sync"
	"sync/atomic"
	"testing"
)

type orderCreated struct {
	ID string
}

type orderPaid struct {
	ID string
}

func TestPubSubAndUnsubscribe(t *testing.T) {
	b := New()

	var got []string
	unsub1 := Subscribe(b, func(ev orderCreated) {
		got = append(got, "h1:"+ev.ID)
	})
	Subscribe(b, func(ev orderCreated) {
		got = append(got, "h2:"+ev.ID)
	})
	Subscribe(b, func(ev orderPaid) {
		got = append(got, "paid:"+ev.ID)
	})

	if b.TypeCount() != 2 || b.HandlerCount() != 3 {
		t.Fatalf("counts: types=%d handlers=%d; want 2, 3", b.TypeCount(), b.HandlerCount())
	}

	Publish(b, orderCreated{ID: "A1"})
	if len(got) != 2 {
		t.Fatalf("expected 2 deliveries, got %v", got)
	}

	// Idempotent unsubscribe
	unsub1()
	unsub1()
	if b.HandlerCount() != 2 {
		t.Fatalf("after unsubscribe handler count = %d; want 2", b.HandlerCount())
	}

	Publish(b, orderCreated{ID: "A2"})
	if len(got) != 3 {
		t.Fatalf("expected 3 total deliveries, got %v", got)
	}
}

func TestReentrantPublishAndSubscribeNoDeadlock(t *testing.T) {
	b := New()

	var paidCalled atomic.Bool
	Subscribe(b, func(ev orderCreated) {
		Subscribe(b, func(p orderPaid) {
			paidCalled.Store(true)
		})
		Publish(b, orderPaid(ev))
	})

	Publish(b, orderCreated{ID: "R1"})
	if !paidCalled.Load() {
		t.Fatal("re-entrant handler was not invoked")
	}
}

func TestConcurrentPubSub(t *testing.T) {
	b := New()
	var count atomic.Int64

	unsub := Subscribe(b, func(ev orderCreated) {
		count.Add(1)
	})
	defer unsub()

	var wg sync.WaitGroup
	for g := 0; g < 20; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				Publish(b, orderCreated{ID: "X"})
			}
		}()
	}
	wg.Wait()

	if count.Load() != 2000 {
		t.Fatalf("count = %d; want 2000", count.Load())
	}
}
