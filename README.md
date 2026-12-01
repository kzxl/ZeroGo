# ZeroGo

**Sovereign, Zero-Dependency Go Tier (`github.com/kzxl/ZeroGo`)** within **`ZeroUniverse`**.

`ZeroGo` consolidates and modularizes `ZeroUniverse`'s core Go infrastructure (`GoCache`, `GoFlow`, `GoHTTP`, `GoValidate`) alongside the `ZeroWire` binary framing codec and typed `EventBus` into a single **standard-library-only** Go monorepo (`0` external dependencies in `go.mod`).

---

## Modular Architecture (6 Domain Pillars)

| Pillar | Packages | Key Capabilities |
| :--- | :--- | :--- |
| **Caching** | `cache` | Sharded generic `Cache[K, V]` (`maphash` type-optimized hashing), per-key TTL, LRU/LFU eviction, atomic stats. |
| **Concurrency** | `concurrency/{pool,parallel,pipeline,batch,fanout,errgroup,future}` | `ants`-inspired worker pool (`Pool`, `PoolFunc`) with idle worker expiry, panic recovery, dynamic `Tune`; generic `Map`/`Filter`/`Reduce`, DAG `pipeline`, auto-flushing `batch`, scatter-gather `fanout`, context-aware `errgroup` & `future`. |
| **Resilience** | `resilience/{retry,circuit,ratelimit}` | Exponential backoff + jitter (`CalculateBackoff`, `SleepContext`), 3-state circuit breaker (`Closed`/`Open`/`HalfOpen`), token-bucket rate limiter. |
| **HTTP Client** | `httpclient` | Fluent chainable client, `RoundTripFunc` middleware chain, context-aware retry with body replay & response body cleanup. |
| **Validation** | `validate` | Struct-tag validator (`required`, `min`/`max`/`len`, `gt`/`gte`/`lt`/`lte`, `email`, `url`, `ip`, `regex` with `sync.Map` cache, `datetime`), nested structs/slices, custom rules. |
| **Engine, Wire & Bus** | `engine`, `wire`, `bus` | Pool-backed task execution `Engine`; `ZeroWire` CRC16-CCITT (`0x1021`/`0xFFFF` LE) binary codec & noisy-stream resync (`0 allocs/op` hot paths); deadlock-free typed `EventBus` with unsubscribe. |

```text
ZeroGo/
├── go.mod                  # module github.com/kzxl/ZeroGo (0 external dependencies)
├── LICENSE                 # MIT License
├── cache/                  # cache.go, shard.go, hash.go, options.go, stats.go
├── concurrency/
│   ├── pool/               # pool.go, pool_func.go, worker.go, options.go, metrics.go, errors.go
│   ├── parallel/
│   ├── pipeline/
│   ├── batch/
│   ├── fanout/
│   ├── errgroup/
│   └── future/
├── resilience/
│   ├── retry/              # retry.go, backoff.go (shared CalculateBackoff & SleepContext)
│   ├── circuit/
│   └── ratelimit/
├── httpclient/             # client.go, request.go, response.go, middleware.go, retry.go
├── validate/               # validate.go, tag.go, rules.go, rules_numeric.go, rules_string.go, rules_format.go, errors.go
├── engine/                 # engine.go (concurrent task dispatcher)
├── wire/                   # crc16.go, frame.go, stream.go (ZeroC ZeroWire parity)
├── bus/                    # eventbus.go (snapshot-safe typed pub/sub)
└── examples/
    ├── demo/
    └── benchmark/
```

---

## Quick Start & Verification

```bash
cd ZeroGo
go vet ./...
go test -count=1 ./...
go build ./...
```

---

## License

Architected and developed by **Phong Võ** (`kzxl`). Released under the **MIT License** ([LICENSE](LICENSE)).
