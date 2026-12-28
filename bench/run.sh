#!/bin/bash
set -eo pipefail
export MSYS_NO_PATHCONV=1
# The pinned Blood toolchain is an x86-64 binary.
export DOCKER_DEFAULT_PLATFORM="${DOCKER_DEFAULT_PLATFORM:-linux/amd64}"
# The fake Discord and traffic come from github.com/infinitytmbots/discord.blood (MIT).
fake=0c0f15928809c046c913926b27b38f497c738596
here=$(cd "$(dirname "$0")" && (pwd -W 2>/dev/null || pwd))
usage() {
    cat <<'EOF'
Use Docker with six CPU cores and close other programs first.
  bash bench/run.sh build
  bash bench/run.sh ours {none|typed|cache} servers shards
  bash bench/run.sh go {raw|typed|full} servers shards

For example, bash bench/run.sh ours typed 10000 8
Blood none reads only the fields the bot uses.
Go raw decodes registered events and parses message creates and edits again.
Both typed modes leave the cache off.
Blood cache uses typed events and a shared limit of 10,000 records.
Go full uses the fork's default state, which does not retain messages.
EOF
}
if [ "$1" = --help ]; then usage; exit 0; fi
if [ "$1" = build ]; then
    mkdir -p "$here/certs"
    curl -fsSL "https://raw.githubusercontent.com/infinitytmbots/discord.blood/$fake/benchmarks/traffic.json" -o "$here/certs/traffic.json" &&
    docker build -t bench-fake "https://github.com/infinitytmbots/discord.blood.git#$fake:benchmarks/fake" &&
    docker build -t blood-toolchain:0.0.25 "$here/../docker" &&
    docker build -t bench-ours -f "$here/Dockerfile" "$here/.." &&
    docker build -t bench-go "$here/go"
    exit
fi
bot=$1 mode=$2 servers=$3 shards=$4 events=400000
case "$bot $mode" in
    "ours none"|"ours typed"|"ours cache"|"go raw"|"go typed"|"go full") ;;
    *) usage >&2; exit 2 ;;
esac
if [[ $# != 4 || ! $servers =~ ^[1-9][0-9]*$ || ! $shards =~ ^[1-9][0-9]*$ || $servers -lt $shards ]]; then
    echo "Expected positive server and shard counts with at least one server per shard" >&2
    exit 2
fi
ask() { curl -fsS -m 200 "http://127.0.0.1:18080/control/$1"; }
field() { grep -oE "\"$2\":[-0-9.e+]+" <<<"$1" | head -1 | cut -d: -f2; }
cpu() { docker exec bench-bot cat /sys/fs/cgroup/cpu.stat | awk '/usage_usec/{print $2}'; }
mem() { docker exec bench-bot sh -c 'cat /sys/fs/cgroup/memory.current /sys/fs/cgroup/memory.stat' | awk 'NR==1{m=$1} $1=="inactive_file"{m-=$2} END{printf "%.0f", m/1e6}'; }
clean() { docker rm -f bench-bot bench-discord >/dev/null 2>&1 || true; docker network rm bench >/dev/null 2>&1 || true; }
clean; trap clean EXIT; rm -f "$here/certs/ca.pem"
docker network create --subnet 7.77.77.0/24 bench >/dev/null || exit 1
# On this network the fake is discord.com. Only the bot's container trusts its certificate.
docker run -d --name bench-discord --network bench --network-alias discord.com --network-alias gateway.discord.gg \
    --cpuset-cpus 0-2 -p 127.0.0.1:18080:8080 -v "$here/certs:/certs" bench-fake \
    -traffic /certs/traffic.json -servers "$servers" -shards "$shards" >/dev/null || exit 1
for _ in $(seq 50); do [ -s "$here/certs/ca.pem" ] && break; sleep 0.1; done; sleep 1
docker run -d --name bench-bot --network bench --cpuset-cpus 3-5 -e CACHE="$mode" -e DISCORD_TOKEN=MTEwMDAwMDAwMDAwMDAwMDAwMQ.bench0.not-a-real-token \
    -v "$here/certs/ca.pem:/etc/ssl/certs/ca-certificates.crt:ro" "bench-$bot" >/dev/null || exit 1
ask loaded >/dev/null; sleep 5; idle=$(mem)
a=$(cpu); calm=$(ask "replay?rate=350&seconds=8"); b=$(cpu)
ask "flood?seed=1&events=60000" >/dev/null
c=$(cpu); flood=$(ask "flood?seed=2&events=$events"); d=$(cpu); after=$(mem)
verified=$(ask verify)
wrong=$(grep -oE '"wrong":\[[^]]*\]' <<<"$verified")
if [[ $wrong != '"wrong":[]' || $(field "$calm" lost) != 0 ]]; then
    echo "Verification failed. $wrong, lost replies $(field "$calm" lost)" >&2
    exit 1
fi
if [[ $bot == ours && $mode != none && $verified != *' typed=1'* ]]; then
    echo "Typed handler did not answer" >&2
    exit 1
fi
if [[ $bot == ours && $mode == cache && $verified != *' cached=1'* ]]; then
    echo "No cached message was read" >&2
    exit 1
fi
events=$(field "$flood" events)
rate=$(field "$flood" events_per_second)
median=$(field "$calm" median_ms)
p99=$(field "$calm" p99_ms)
[ "$events" -gt 0 ] || exit 1
printf '%s %s, %s servers, %s shards: %.0f events/s, %.1f us CPU per event, %s MB idle, %s MB after, %.1f%% CPU at 350/s, reply %s ms (p99 %s), %s\n' \
    "$bot" "$mode" "$servers" "$shards" "$rate" "$(awk "BEGIN{print ($d-$c)/$events}")" "$idle" "$after" \
    "$(awk "BEGIN{print ($b-$a)/80000}")" "$median" "$p99" "$wrong"
