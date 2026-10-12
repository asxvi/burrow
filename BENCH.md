# Benchmarks

### Background
`scripts/bench.sh`  runs `redis-benchmark -t set,get -n 1000000 -c 50 -q` with and without `-P 16`

Specs: Apple M1, 8 cores, 8 GB, macOS 26.7. Redis 8.10.2.
## Baseline (commit 0bc769a)

| | Redis | burrow | burrow vs. Redis |
| --- | --- | --- | --- |
| SET, no pipeline | 187k/s (p50 0.151 ms) | 131k/s (p50 0.199 ms) | 70% |
| GET, no pipeline | 178k/s (p50 0.151 ms) | 114k/s (p50 0.199 ms) | 64% |
| SET, `-P 16` | 1.60M/s (p50 0.431 ms) | 604k/s (p50 0.711 ms) | 38% |
| GET, `-P 16` | 2.09M/s (p50 0.311 ms) | 613k/s (p50 0.759 ms) | 29% |


### Findings

- without pipelining both servers are bound by network round trips, so burrow is close to Redis
- with pipelining, server side cost per request dominates and the gap triples. 
    - Suspect: burrow flushes after every reply (.Flush inside of server.handle())
- burrow uses all cores and still loses to single threaded Redis. per request overhead matters more than
  parallelism here.

## Flush batching (commit e616fdf + batching)

pprof under `-P 16` confirmed 91% of CPU was `write` syscall from flushing after each reply.

fix: flush only when the reader has no buffered input left (batch them). reduces number of `write` syscalls

| | Redis | burrow before | burrow after | burrow vs. Redis |
| --- | --- | --- | --- | --- |
| SET, no pipeline | 175k/s (p50 0.151 ms) | 131k/s (p50 0.199 ms) | 133k/s (p50 0.191 ms) | 76% |
| GET, no pipeline | 190k/s (p50 0.151 ms) | 114k/s (p50 0.199 ms) | 133k/s (p50 0.191 ms) | 70% |
| SET, `-P 16` | 1.61M/s (p50 0.431 ms) | 604k/s (p50 0.711 ms) | 1.54M/s (p50 0.287 ms) | 96% |
| GET, `-P 16` | 2.08M/s (p50 0.311 ms) | 613k/s (p50 0.759 ms) | 1.76M/s (p50 0.239 ms) | 85% |

### Findings

- no pipeline unchanged, as expected
- pipelined throughput up 2.5 to 2.9 times, p50 latency now below Redis (bc parallel goroutines vs one thread)
- pprof after: `write` 91% → 39%,  ~4 times less CPU per request
- store mutex contention now visible (about 8.5%, writers on one lock)
