# burrow

Redis compatible kv server in Go.

## Run

```sh
go run ./cmd/burrow          # :6380
redis-cli -p 6380            # or nc localhost 6380
```

Supports standard `GET`, `SET`, `DEL`, `PING`.

## Benchmarks

Apple M1, `redis-benchmark` with 50 clients and 100k random keys. Full results in [BENCH.md](BENCH.md).

| | burrow | vs. Redis |
| --- | --- | --- |
| SET, pipelined (`-P 16`) | 1.39M/s | 116% |
| GET, pipelined (`-P 16`) | 1.53M/s | 89% |
| no pipeline | about 120k/s | about 75% |

Profiling showed 91% of CPU in `write` syscalls; batching replies made pipelined throughput 2.5 times faster.

## Test

```sh
go test -race ./...
go test -run '^$' -fuzz FuzzReader ./internal/resp
scripts/bench.sh             # compare vs Redis
```

## Status

- [x] TCP server, goroutine per client
- [x] RESP protocol, pipelining, inline commands
- [x] Profile and tuning: batched writes, sharded store
- [ ] Durability: append only log, crash recovery
- [ ] Compaction

## Resources

- [Profiling Go with pprof](https://oneuptime.com/blog/post/2026-01-07-go-pprof-profiling/view)
- [Bitcask paper](https://riak.com/assets/bitcask-intro.pdf)
- [](https://topic.alibabacloud.com/a/implementation-of-the-bitcask-storage-model-merge-and-hint-files_8_8_31516931.html)