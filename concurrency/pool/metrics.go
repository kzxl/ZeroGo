package pool

import "time"

// PoolMetrics contains pool performance statistics.
type PoolMetrics struct {
	Workers    int
	Running    int
	Idle       int
	Capacity   int
	Submitted  int64
	Completed  int64
	Failed     int64
	Panicked   int64
	Waiting    int
	AvgLatency time.Duration
	MaxLatency time.Duration
}

// Metrics returns pool performance metrics.
func (p *Pool) Metrics() PoolMetrics {
	completed := p.completed.Load()
	var avgLatency time.Duration
	if completed > 0 {
		avgLatency = time.Duration(p.totalTime.Load() / completed)
	}

	running := p.Running()
	cap := p.Cap()
	p.lock.Lock()
	idle := p.workers.len()
	p.lock.Unlock()

	return PoolMetrics{
		Workers:    cap,
		Running:    running,
		Idle:       idle,
		Capacity:   cap,
		Submitted:  p.submitted.Load(),
		Completed:  completed,
		Failed:     p.failed.Load(),
		Panicked:   p.panicked.Load(),
		Waiting:    p.Waiting(),
		AvgLatency: avgLatency,
		MaxLatency: time.Duration(p.maxLatency.Load()),
	}
}
