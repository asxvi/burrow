# benchmarks

### background
`scripts/bench.sh`  runs `redis-benchmark -t set,get -n 1000000 -c 50 -r 100000 -q` with and without `-P 16`

[redis-benchmark ref](https://redis.io/docs/latest/operate/oss_and_stack/management/optimization/benchmarks/)

specs: Apple M1, 8 cores, 8 GB, macOS 26.7. Redis 8.10.2.

## Baseline (commit 0bc769a)

| | Redis | burrow | burrow vs. Redis |
| --- | --- | --- | --- |
| SET, no pipeline | 187k/s (p50 0.151 ms) | 131k/s (p50 0.199 ms) | 70% |
| GET, no pipeline | 178k/s (p50 0.151 ms) | 114k/s (p50 0.199 ms) | 64% |
| SET, `-P 16` | 1.60M/s (p50 0.431 ms) | 604k/s (p50 0.711 ms) | 38% |
| GET, `-P 16` | 2.09M/s (p50 0.311 ms) | 613k/s (p50 0.759 ms) | 29% |

### findings

- without pipelining both servers are bound by network round trips, so burrow is close to Redis
- with pipelining, server side cost per request dominates and the gap triples. 
    - Suspect: burrow flushes after every reply (.Flush inside of server.handle())
- burrow uses all cores and still loses to single threaded Redis. per request overhead matters more than
  parallelism here.

---

## Flush() batching (commit e616fdf)

pprof under `-P 16` confirmed 91% of CPU was `write` syscall from flushing after each reply.

fix: flush only when the reader has no buffered input left (batch them). reduces number of `write` syscalls

| | Redis | burrow before | burrow after | burrow vs. Redis |
| --- | --- | --- | --- | --- |
| SET, no pipeline | 175k/s (p50 0.151 ms) | 131k/s (p50 0.199 ms) | 133k/s (p50 0.191 ms) | 76% |
| GET, no pipeline | 190k/s (p50 0.151 ms) | 114k/s (p50 0.199 ms) | 133k/s (p50 0.191 ms) | 70% |
| SET, `-P 16` | 1.61M/s (p50 0.431 ms) | 604k/s (p50 0.711 ms) | 1.54M/s (p50 0.287 ms) | 96% |
| GET, `-P 16` | 2.08M/s (p50 0.311 ms) | 613k/s (p50 0.759 ms) | 1.76M/s (p50 0.239 ms) | 85% |

### findings

- no pipeline unchanged, as expected
- pipelined throughput up 2.5 to 2.9 times, p50 latency now below Redis (bc parallel goroutines vs one thread)
- pprof after: `write` 91% -> 39%,  ~4 times less CPU per request
- store mutex contention now visible (about 8.5%, writers on one lock)

---

## Sharded store (branch exp/sharded)

`go test -run '^$' -bench Set -cpu 1,4,8 -count 10 ./internal/store`, compared with `benchstat`.
One `sync.Mutex` over one map vs. 16 shards (each its own map + mutex, picked by `maphash`).

| cores | one lock | 16 shards | change |
| --- | --- | --- | --- |
| 1 | 42 ns/op | 58 ns/op | +37% |
| 4 | 141 ns/op | 42 ns/op | −70% |
| 8 | 156 ns/op | 75 ns/op | −52% |

### End to end with random keys
spread request over 100k keys(`-r 100000`)

| | Redis | burrow one lock | burrow sharded | change |
| --- | --- | --- | --- | --- |
| SET, no pipeline | 161k/s | 123k/s (107k to 134k) | 120k/s (109k to 137k) | none |
| GET, no pipeline | 159k/s | 116k/s (114k to 121k) | 122k/s (116k to 130k) | none |
| SET, `-P 16` | 1.20M/s | 1.02M/s (0.77M to 1.30M) | 1.39M/s (1.23M to 1.58M) | +37% |
| GET, `-P 16` | 1.73M/s | 1.18M/s (0.92M to 1.41M) | 1.53M/s (1.44M to 1.68M) | +29% |

### findings
- M1 has 4 cores so performance peaks. Nevertheless, the tradeoff is prolly worth it
- sharding removes most contention. 1 core pays for hashing with no contention to save
- sharding lifts pipelined throughput about 30%. no pipeline stays round trip bound
- verdict: ***keep sharding*** yer
