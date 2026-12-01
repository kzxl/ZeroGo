// Package pool provides a high-performance, production-grade goroutine worker pool.
//
// Key features:
//   - Worker goroutine reuse via sync.Pool
//   - Automatic expiry purge of idle workers (scavenger goroutine)
//   - sync.Cond based blocking (no spin loops)
//   - Nonblocking mode and MaxBlockingTasks backpressure
//   - Panic recovery with configurable handler
//   - Lock-free metrics via atomic counters and runtime Tune resizing
package pool

import (
	"sync"
	"sync/atomic"
	"time"
)

// Pool is a high-performance goroutine pool.
type Pool struct {
	capacity       atomic.Int32 // 0 = unlimited
	expiryDuration time.Duration
	nonblocking    bool
	maxBlocking    int
	preAlloc       bool
	panicHandler   PanicHandler
	logger         Logger

	running  atomic.Int32
	closed   atomic.Bool
	blocking atomic.Int32

	workers     *workerStack
	workerCache sync.Pool
	lock        sync.Locker
	cond        *sync.Cond

	purgeDone chan struct{}
	stopPurge chan struct{}
	allDone   chan struct{}
	once      sync.Once

	taskWg sync.WaitGroup

	submitted  atomic.Int64
	completed  atomic.Int64
	failed     atomic.Int64
	panicked   atomic.Int64
	totalTime  atomic.Int64 // nanoseconds
	maxLatency atomic.Int64 // nanoseconds
}

// New creates a new goroutine pool.
// capacity: max number of concurrent goroutines. 0 = unlimited.
func New(capacity int, opts ...Option) (*Pool, error) {
	if capacity < 0 {
		return nil, ErrInvalidSize
	}

	p := &Pool{
		expiryDuration: time.Second,
		purgeDone:      make(chan struct{}),
		stopPurge:      make(chan struct{}),
		allDone:        make(chan struct{}),
	}
	p.capacity.Store(int32(capacity))

	for _, opt := range opts {
		opt(p)
	}

	p.lock = &sync.Mutex{}
	p.cond = sync.NewCond(p.lock)

	if p.preAlloc && capacity > 0 {
		p.workers = newWorkerStack(capacity)
	} else {
		p.workers = newWorkerStack(0)
	}

	p.workerCache.New = func() any {
		return &worker{
			pool: p,
			task: make(chan func(), 1),
		}
	}

	if p.expiryDuration > 0 {
		go p.purgeStaleWorkers()
	}

	return p, nil
}

func (p *Pool) purgeStaleWorkers() {
	ticker := time.NewTicker(p.expiryDuration)
	defer func() {
		ticker.Stop()
		close(p.purgeDone)
	}()

	for {
		select {
		case <-ticker.C:
		case <-p.stopPurge:
			return
		}

		if p.IsClosed() {
			return
		}

		p.lock.Lock()
		expired := p.workers.refresh(p.expiryDuration)
		p.lock.Unlock()

		for _, w := range expired {
			w.task <- nil
		}

		if p.Running() == 0 || p.Waiting() > 0 {
			p.cond.Broadcast()
		}
	}
}

// Submit sends a task to the pool for execution.
func (p *Pool) Submit(task func()) error {
	if p.IsClosed() {
		return ErrPoolClosed
	}

	p.taskWg.Add(1)
	p.submitted.Add(1)

	w, err := p.retrieveWorker()
	if err != nil {
		p.taskWg.Done()
		p.submitted.Add(-1)
		return err
	}

	w.task <- task
	return nil
}

// TrySubmit submits a task without blocking. Returns false if pool is full or closed.
func (p *Pool) TrySubmit(task func()) bool {
	if p.IsClosed() {
		return false
	}

	p.taskWg.Add(1)
	p.submitted.Add(1)

	p.lock.Lock()
	w := p.workers.pop()
	if w != nil {
		p.lock.Unlock()
		w.task <- task
		return true
	}

	cap := p.Cap()
	if cap == 0 || p.Running() < cap {
		p.lock.Unlock()
		w = p.workerCache.Get().(*worker)
		w.run()
		w.task <- task
		return true
	}
	p.lock.Unlock()

	p.taskWg.Done()
	p.submitted.Add(-1)
	return false
}

func (p *Pool) retrieveWorker() (*worker, error) {
	p.lock.Lock()

	if w := p.workers.pop(); w != nil {
		p.lock.Unlock()
		return w, nil
	}

	cap := int(p.capacity.Load())
	if cap == 0 || int(p.running.Load()) < cap {
		p.lock.Unlock()
		w := p.workerCache.Get().(*worker)
		w.run()
		return w, nil
	}

	if p.nonblocking {
		p.lock.Unlock()
		return nil, ErrPoolOverload
	}

	if p.maxBlocking > 0 && int(p.blocking.Load()) >= p.maxBlocking {
		p.lock.Unlock()
		return nil, ErrPoolOverload
	}

	p.blocking.Add(1)
	defer p.blocking.Add(-1)

	for {
		if p.IsClosed() {
			p.lock.Unlock()
			return nil, ErrPoolClosed
		}

		p.cond.Wait()

		if w := p.workers.pop(); w != nil {
			p.lock.Unlock()
			return w, nil
		}

		if p.IsClosed() {
			p.lock.Unlock()
			return nil, ErrPoolClosed
		}
	}
}

func (p *Pool) revertWorker(w *worker) bool {
	if p.IsClosed() {
		return false
	}

	cap := int(p.capacity.Load())
	if cap > 0 && int(p.running.Load()) > cap {
		return false
	}

	w.lastUsed.Store(time.Now().UnixNano())

	p.lock.Lock()
	p.workers.push(w)
	p.cond.Signal()
	p.lock.Unlock()

	return true
}

// Wait blocks until all submitted tasks are completed.
func (p *Pool) Wait() {
	p.taskWg.Wait()
}

// Release closes the pool.
func (p *Pool) Release() {
	if !p.closed.CompareAndSwap(false, true) {
		return
	}

	if p.expiryDuration > 0 {
		close(p.stopPurge)
		<-p.purgeDone
	}

	p.lock.Lock()
	p.workers.reset()
	p.lock.Unlock()

	p.cond.Broadcast()
}

// Close is an alias for Release.
func (p *Pool) Close() {
	p.Release()
}

// Reboot restarts a released pool.
func (p *Pool) Reboot() {
	if !p.closed.CompareAndSwap(true, false) {
		return
	}

	p.once = sync.Once{}
	p.allDone = make(chan struct{})
	p.stopPurge = make(chan struct{})
	p.purgeDone = make(chan struct{})

	if p.expiryDuration > 0 {
		go p.purgeStaleWorkers()
	}
}

// Tune changes the pool capacity at runtime.
func (p *Pool) Tune(size int) {
	old := p.capacity.Load()
	if size < 0 || int32(size) == old {
		return
	}
	p.capacity.Store(int32(size))

	if int32(size) > old {
		diff := int(int32(size) - old)
		for i := 0; i < diff; i++ {
			p.cond.Signal()
		}
	}
}

// Running returns the number of active goroutines.
func (p *Pool) Running() int {
	return int(p.running.Load())
}

// Free returns the number of available goroutines.
func (p *Pool) Free() int {
	cap := p.Cap()
	if cap == 0 {
		return -1
	}
	return cap - p.Running()
}

// Cap returns the pool capacity.
func (p *Pool) Cap() int {
	return int(p.capacity.Load())
}

// Waiting returns the number of goroutines blocked on Submit.
func (p *Pool) Waiting() int {
	return int(p.blocking.Load())
}

// IsClosed checks if the pool is closed.
func (p *Pool) IsClosed() bool {
	return p.closed.Load()
}

// ActiveWorkers returns the number of running workers (alias for Running).
func (p *Pool) ActiveWorkers() int {
	return p.Running()
}

func (p *Pool) addRunning(delta int32) int32 {
	return p.running.Add(delta)
}

// Resize is an alias for Tune.
func (p *Pool) Resize(n int) {
	p.Tune(n)
}

// SubmitWithError wraps an error-returning task.
func (p *Pool) SubmitWithError(task func() error) error {
	return p.Submit(func() {
		if err := task(); err != nil {
			p.failed.Add(1)
		}
	})
}
