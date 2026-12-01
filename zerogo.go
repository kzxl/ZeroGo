// Package zerogo is the root entry point of the ZeroGo sovereign Go tier
// within ZeroUniverse.
//
// ZeroGo provides a zero-dependency, modular standard-library-only toolkit
// organized across six domain pillars:
//   - cache: Sharded generic in-memory cache (LRU/LFU, TTL, maphash)
//   - concurrency: Worker pools, parallel ops, pipelines, batching, fanout, errgroup, future
//   - resilience: Exponential backoff retry, circuit breaker, token-bucket rate limiter
//   - httpclient: Fluent HTTP client with middleware chain and context-aware retry
//   - validate: Struct-tag validator with cached regex and custom rules
//   - engine, wire, bus: Task execution engine, ZeroWire binary framing, and typed EventBus
package zerogo
