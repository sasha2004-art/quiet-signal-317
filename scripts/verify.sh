#!/usr/bin/env bash
# Проверка идемпотентности и согласованности состояния на живом сервере.
# Использование: BASE_URL=https://room.contestprod.ru ./scripts/verify.sh
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

command -v curl >/dev/null || { echo "curl is required" >&2; exit 1; }
command -v jq >/dev/null || { echo "jq is required" >&2; exit 1; }

HOST_JAR="$TMP/host.jar"
GUEST_JAR="$TMP/guest.jar"

post() { # jar path json
  curl -sS -f -b "$1" -c "$1" -H 'Content-Type: application/json' -d "$3" "$BASE_URL$2"
}
get() { # jar path
  curl -sS -f -b "$1" "$BASE_URL$2"
}

echo "base: $BASE_URL"

create="$(post "$HOST_JAR" /api/rooms '{"name":"Аня"}')"
code="$(jq -r '.room.code' <<<"$create")"
version="$(jq -r '.room.version' <<<"$create")"
echo "room: $code (v$version)"

join="$(post "$GUEST_JAR" "/api/rooms/$code/join" '{"name":"Боря"}')"
version="$(jq -r '.room.version' <<<"$join")"
players="$(jq -r '.room.participants | length' <<<"$join")"
echo "joined: v$version, participants=$players"
test "$players" -eq 2

game_id="$(get "$HOST_JAR" "/api/catalog" | jq -r '.games[0].id')"
game="$(post "$HOST_JAR" "/api/rooms/$code/game" "{\"gameId\":\"$game_id\",\"expectedVersion\":$version,\"commandId\":\"verify-game\"}")"
version="$(jq -r '.version' <<<"$game")"
echo "game selected: v$version"

ready="$(post "$HOST_JAR" "/api/rooms/$code/ready" '{"ready":true,"commandId":"verify-ready-dup"}')"
version="$(jq -r '.version' <<<"$ready")"
for _ in $(seq 1 100); do
  post "$HOST_JAR" "/api/rooms/$code/ready" '{"ready":true,"commandId":"verify-ready-dup"}' >/dev/null
  sleep 0.06
done
after="$(get "$HOST_JAR" "/api/rooms/$code" | jq -r '.room.version')"
if [ "$version" -ne "$after" ]; then
  echo "FAIL: duplicate ready changed version $version -> $after" >&2
  exit 1
fi
echo "duplicates: 100, version unchanged (v$after)"

post "$GUEST_JAR" "/api/rooms/$code/ready" '{"ready":true,"commandId":"verify-guest-ready"}' >/dev/null
version="$(get "$GUEST_JAR" "/api/rooms/$code" | jq -r '.room.version')"

launch="$(post "$HOST_JAR" "/api/rooms/$code/launch" "{\"expectedVersion\":$version,\"commandId\":\"verify-launch-1\"}")"
launch_id="$(jq -r '.launchId' <<<"$launch")"
game_url="$(jq -r '.gameUrl' <<<"$launch")"
test -n "$launch_id"
test -n "$game_url"
echo "launched: $launch_id"

launch2="$(post "$HOST_JAR" "/api/rooms/$code/launch" "{\"expectedVersion\":$(get "$HOST_JAR" "/api/rooms/$code" | jq -r '.room.version'),\"commandId\":\"verify-launch-2\"}")"
launch_id2="$(jq -r '.launchId' <<<"$launch2")"
if [ "$launch_id" != "$launch_id2" ]; then
  echo "FAIL: second launch created a new id: $launch_id vs $launch_id2" >&2
  exit 1
fi
echo "second launch: same id (no duplicate tab)"

snap_host="$(get "$HOST_JAR" "/api/rooms/$code" | jq -S '.room')"
snap_guest="$(get "$GUEST_JAR" "/api/rooms/$code" | jq -S '.room')"
if [ "$snap_host" != "$snap_guest" ]; then
  echo "FAIL: host and guest snapshots diverged" >&2
  diff <(printf '%s\n' "$snap_host") <(printf '%s\n' "$snap_guest") >&2 || true
  exit 1
fi

echo "snapshots: identical"
echo "RESULT: duplicates=0 divergence=0 launch_id=$launch_id"
