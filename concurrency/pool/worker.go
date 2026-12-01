package pool

import (
	"runtime/debug"
	"sync/atomic"
	"time"
)

// worker represents a reusable goroutine that processes tasks.
type worker struct {
	pool     *Pool
	task     chan func()
	lastUsed atomic.Int64 // unix nano
}

// run starts the worker goroutine loop.
func (w *worker) run() {
	w.pool.addRunning(1)
	go func() {
		defer func() {
			w.pool.addRunning(-1)
			w.pool.workerCache.Put(w)
			w.pool.cond.Signal()
		}()

		for fn := range w.task {
			if fn == nil {
				return
			}

			start := time.Now()
			func() {
				defer func() {
					if r := recover(); r != nil {
						w.pool.panicked.Add(1)
						if w.pool.panicHandler != nil {
							w.pool.panicHandler(r)
						} else if w.pool.logger != nil {
							w.pool.logger.Printf("zerogo/concurrency/pool: worker panic: %v\n%s\n", r, debug.Stack())
						}
					}
				}()
				fn()
			}()

			elapsed := time.Since(start).Nanoseconds()
			w.pool.completed.Add(1)
			w.pool.totalTime.Add(elapsed)

			for {
				cur := w.pool.maxLatency.Load()
				if elapsed <= cur || w.pool.maxLatency.CompareAndSwap(cur, elapsed) {
					break
				}
			}

			w.pool.taskWg.Done()

			if ok := w.pool.revertWorker(w); !ok {
				return
			}
		}
	}()
}

// workerStack is a LIFO stack for worker reuse with expiry support.
type workerStack struct {
	items  []*worker
	expiry []*worker
}

func newWorkerStack(size int) *workerStack {
	return &workerStack{
		items: make([]*worker, 0, size),
	}
}

func (ws *workerStack) len() int {
	return len(ws.items)
}

func (ws *workerStack) isEmpty() bool {
	return len(ws.items) == 0
}

func (ws *workerStack) push(w *worker) {
	ws.items = append(ws.items, w)
}

func (ws *workerStack) pop() *worker {
	n := len(ws.items)
	if n == 0 {
		return nil
	}
	w := ws.items[n-1]
	ws.items[n-1] = nil
	ws.items = ws.items[:n-1]
	return w
}

func (ws *workerStack) refresh(duration time.Duration) []*worker {
	n := len(ws.items)
	if n == 0 {
		return nil
	}

	expiryTime := time.Now().Add(-duration).UnixNano()

	lo, hi := 0, n-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if expiryTime < ws.items[mid].lastUsed.Load() {
			hi = mid - 1
		} else {
			lo = mid + 1
		}
	}
	index := hi

	ws.expiry = ws.expiry[:0]
	if index >= 0 {
		ws.expiry = append(ws.expiry, ws.items[:index+1]...)
		m := copy(ws.items, ws.items[index+1:])
		for i := m; i < n; i++ {
			ws.items[i] = nil
		}
		ws.items = ws.items[:m]
	}

	return ws.expiry
}

func (ws *workerStack) reset() {
	for i, w := range ws.items {
		w.task <- nil
		ws.items[i] = nil
	}
	ws.items = ws.items[:0]
}
