#!/bin/sh
# Builds the stress bot and runs it against the fake Discord in stress/fake. Exits with 1 if an event was lost.
# Needs blood and a built fake. Settings: SHARDS EVENTS WORKERS WORK_US FAULTS REFUSE LIMIT
cd "$(dirname "$0")/.." || exit 1
# Linking straight into a folder shared from Windows sometimes fails, so build in /tmp.
blood build stress.main --release -o /tmp/stress-bot || exit 1
./stress/fake/fake & fake=$!
trap 'kill $fake' EXIT
sleep 0.5
timeout "${LIMIT:-60}" /tmp/stress-bot; code=$?
curl --fail-with-body -sS http://127.0.0.1:18090/stats || exit 1
exit $code
