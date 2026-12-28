#!/bin/bash
# Compares discordblood with the discordgo fork. Needs Docker and 6 CPU cores. Close other programs first.
#   bash bench/run.sh build             builds the images
#   bash bench/run.sh ours none 10000 8 one run: bot, mode, servers, shards
# Modes: "ours none", "go typed" (cache off), "go full" (default cache), "go raw" (reads only the fields the bot uses).
# The fake Discord and its traffic come from github.com/infinitytmbots/discord.blood (MIT), at a fixed commit.
export MSYS_NO_PATHCONV=1
fake=0c0f15928809c046c913926b27b38f497c738596
here=$(cd "$(dirname "$0")" && (pwd -W 2>/dev/null || pwd))
mkdir -p "$here/certs"
if [ "$1" = build ]; then
    curl -fsSL "https://raw.githubusercontent.com/infinitytmbots/discord.blood/$fake/benchmarks/traffic.json" -o "$here/certs/traffic.json" &&
    docker build -t bench-fake "https://github.com/infinitytmbots/discord.blood.git#$fake:benchmarks/fake" &&
    docker build -t blood-toolchain:0.0.25 "$here/../docker" &&
    docker build -t bench-ours -f "$here/Dockerfile" "$here/.." &&
    docker build -t bench-go "$here/go"
    exit
fi
bot=$1 mode=$2 servers=$3 shards=$4 events=400000
ask() { curl -s -m 200 "http://127.0.0.1:18080/control/$1"; }
field() { grep -oE "\"$2\":[-0-9.e+]+" <<<"$1" | head -1 | cut -d: -f2; }
cpu() { docker exec bench-bot cat /sys/fs/cgroup/cpu.stat | awk '/usage_usec/{print $2}'; }
mem() { docker exec bench-bot sh -c 'cat /sys/fs/cgroup/memory.current /sys/fs/cgroup/memory.stat' | awk 'NR==1{m=$1} $1=="inactive_file"{m-=$2} END{printf "%.0f", m/1e6}'; }
clean() { docker rm -f bench-bot bench-discord >/dev/null 2>&1; docker network rm bench >/dev/null 2>&1; }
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
wrong=$(ask verify | grep -oE '"wrong":\[[^]]*\]')
printf '%s %s, %s servers, %s shards: %.0f events/s, %.1f us CPU per event, %s MB idle, %s MB after, %.1f%% CPU at 350/s, reply %s ms (p99 %s), %s\n' \
    "$bot" "$mode" "$servers" "$shards" "$(field "$flood" events_per_second)" "$(awk "BEGIN{print ($d-$c)/$events}")" "$idle" "$after" \
    "$(awk "BEGIN{print ($b-$a)/80000}")" "$(field "$calm" median_ms)" "$(field "$calm" p99_ms)" "$wrong"
[ "$wrong" = '"wrong":[]' ]
