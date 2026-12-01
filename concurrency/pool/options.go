package pool

import "time"

// Option configures the pool.
type Option func(*Pool)

// Workers sets the pool capacity. 0 = unlimited.
func Workers(n int) Option {
	return func(p *Pool) { p.capacity.Store(int32(n)) }
}

// ExpiryDuration sets how long idle workers live before being purged.
// Default: 1 second. Set 0 to disable purging.
func ExpiryDuration(d time.Duration) Option {
	return func(p *Pool) { p.expiryDuration = d }
}

// Nonblocking makes Submit return ErrPoolOverload instead of blocking.
func Nonblocking() Option {
	return func(p *Pool) { p.nonblocking = true }
}

// MaxBlockingTasks limits how many goroutines can block on Submit.
// 0 = no limit.
func MaxBlockingTasks(n int) Option {
	return func(p *Pool) { p.maxBlocking = n }
}

// PreAlloc pre-allocates the worker stack.
func PreAlloc() Option {
	return func(p *Pool) { p.preAlloc = true }
}

// OnPanic sets the panic handler for worker goroutines.
func OnPanic(handler PanicHandler) Option {
	return func(p *Pool) { p.panicHandler = handler }
}

// WithLogger sets a custom logger.
func WithLogger(l Logger) Option {
	return func(p *Pool) { p.logger = l }
}

// QueueSize is kept for backwards compatibility (maps to capacity).
func QueueSize(n int) Option {
	return Workers(n)
}
