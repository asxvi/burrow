# Benchmarks

`scripts/bench.sh`  runs `redis-benchmark -t set,get -n 1000000 -c 50 -q` with and without `-P 16`

## Baseline (commit 0bc769a)

Apple M1, 8 cores, 8 GB, macOS 26.7. Redis 8.10.2.

| | Redis | burrow | burrow vs. Redis |
| --- | --- | --- | --- |
| SET, no pipeline | 187k/s (p50 0.151 ms) | 131k/s (p50 0.199 ms) | 70% |
| GET, no pipeline | 178k/s (p50 0.151 ms) | 114k/s (p50 0.199 ms) | 64% |
| SET, `-P 16` | 1.60M/s (p50 0.431 ms) | 604k/s (p50 0.711 ms) | 38% |
| GET, `-P 16` | 2.09M/s (p50 0.311 ms) | 613k/s (p50 0.759 ms) | 29% |


### Findings

- without pipelining both servers are bound by network round trips, so burrow is close to Redis
- with pipelining, server side cost per request dominates and the gap triples. 
    - Suspect: burrow flushes after every reply
- burrow uses all cores and still loses to single threaded Redis. per request overhead matters more than
  parallelism here.

**Next:** CPU profile under `-P 16`, flush batching, rerun.