package pool

import "errors"

// Sentinel errors returned by worker pools.
var (
	ErrPoolClosed   = errors.New("pool is closed")
	ErrPoolOverload = errors.New("pool is overloaded (too many goroutines blocked)")
	ErrInvalidSize  = errors.New("invalid pool capacity, should be positive or zero (unlimited)")
)

// PanicHandler handles panics recovered from worker goroutines.
type PanicHandler func(recovered any)

// Logger interface for custom logging.
type Logger interface {
	Printf(format string, args ...any)
}
