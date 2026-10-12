#!/usr/bin/env bash
# desc: runs identical redis-benchmark loads against Redis (:6379) and burrow (:6380).
# usage: ./bench.sh

set -euo pipefail

N=1000000
C=50
BIN="$(mktemp -d)/burrow"

trap 'kill $(jobs -p) 2>/dev/null || true' EXIT # stop both servers on exit

# PING PONG
wait_for() {
	for _ in $(seq 50); do
		redis-cli -p "$1" PING >/dev/null 2>&1 && return
		sleep 0.1
	done
	echo "nothing answered on :$1" >&2
	exit 1
}

# runs the 2 loads on port $2, labeled $1
bench() {
	echo "## $1"
	echo "no pipeline:"
	redis-benchmark -p "$2" -t set,get -n "$N" -c "$C" -r 100000 -q
	echo "pipelined (-P 16):"
	redis-benchmark -p "$2" -t set,get -n "$N" -c "$C" -r 100000 -P 16 -q
}

for port in 6379 6380; do
	if redis-cli -p "$port" PING >/dev/null 2>&1; then
		echo "port $port is already in use; stop that server first" >&2
		exit 1
	fi
done

echo "# $(date +%F) $(git rev-parse --short HEAD), $(sysctl -n machdep.cpu.brand_string) $(sysctl -n hw.ncpu) cores"

redis-server --port 6379 --save '' --appendonly no >/dev/null &
wait_for 6379
bench "Redis $(redis-server --version | awk '{print $3}')" 6379

go build -o "$BIN" ./cmd/burrow # build binary so kill stops the server itself, not jsut run
"$BIN" 2>/dev/null &
wait_for 6380
bench burrow 6380
