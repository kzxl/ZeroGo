// Package bus provides a thread-safe, type-safe in-process EventBus
// for decoupled module communication.
package bus

import (
	"reflect"
	"sync"
)

type subscription struct {
	id uint64
	fn any
}

// EventBus dispatches typed events to registered subscribers.
type EventBus struct {
	mu       sync.RWMutex
	nextID   uint64
	handlers map[reflect.Type][]subscription
}

// New creates a new EventBus.
func New() *EventBus {
	return &EventBus{
		handlers: make(map[reflect.Type][]subscription),
	}
}

// Subscribe registers a handler for event type T and returns an idempotent
// unsubscribe function.
func Subscribe[T any](b *EventBus, handler func(T)) func() {
	if handler == nil {
		return func() {}
	}

	t := reflect.TypeFor[T]()

	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.handlers[t] = append(b.handlers[t], subscription{id: id, fn: handler})
	b.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()

			subs := b.handlers[t]
			for i, s := range subs {
				if s.id == id {
					subs[i] = subs[len(subs)-1]
					subs[len(subs)-1] = subscription{}
					subs = subs[:len(subs)-1]
					break
				}
			}
			if len(subs) == 0 {
				delete(b.handlers, t)
			} else {
				b.handlers[t] = subs
			}
		})
	}
}

// Publish dispatches an event to all subscribers registered for type T.
// Subscribers are snapshotted before invocation so handlers can safely
// subscribe, unsubscribe, or publish nested events without deadlocking.
func Publish[T any](b *EventBus, event T) {
	t := reflect.TypeFor[T]()

	b.mu.RLock()
	subs := b.handlers[t]
	if len(subs) == 0 {
		b.mu.RUnlock()
		return
	}
	snapshot := make([]subscription, len(subs))
	copy(snapshot, subs)
	b.mu.RUnlock()

	for _, s := range snapshot {
		s.fn.(func(T))(event)
	}
}

// TypeCount returns the number of distinct event types with active subscribers.
func (b *EventBus) TypeCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.handlers)
}

// HandlerCount returns the total number of active subscriptions across all types.
func (b *EventBus) HandlerCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	total := 0
	for _, subs := range b.handlers {
		total += len(subs)
	}
	return total
}

// Clear removes all subscriptions from the bus.
func (b *EventBus) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers = make(map[reflect.Type][]subscription)
}
