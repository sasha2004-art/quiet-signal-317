#!/usr/bin/env bash
# Проверка, что комната, чат и игра переживают рестарт сервера.
# Использование: ./scripts/verify-persistence.sh  (нужен собранный bin/room и jq)
set -euo pipefail

BIN="${BIN:-./bin/room}"
PORT="${PORT:-18089}"
BASE_URL="http://127.0.0.1:$PORT"
TMP="$(mktemp -d)"
DB_PATH="$TMP/state.db"
PID=""

cleanup() {
  if [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null; then
    kill -TERM "$PID" 2>/dev/null || true
    wait "$PID" 2>/dev/null || true
  fi
  rm -rf "$TMP"
}
trap cleanup EXIT

command -v jq >/dev/null || { echo "jq is required" >&2; exit 1; }
[ -x "$BIN" ] || { echo "build first: make build" >&2; exit 1; }

start_server() {
  ADDR="127.0.0.1:$PORT" DB_PATH="$DB_PATH" CATALOG_SOURCE=static AUTH_ENABLED=false \
    "$BIN" >>"$TMP/server.log" 2>&1 &
  PID=$!
  for _ in $(seq 1 50); do
    if curl -sf -m 1 "$BASE_URL/api/healthz" >/dev/null; then
      return 0
    fi
    sleep 0.1
  done
  echo "FAIL: server did not start" >&2
  cat "$TMP/server.log" >&2
  exit 1
}

stop_server() {
  kill -TERM "$PID"
  wait "$PID" 2>/dev/null || true
  PID=""
}

post() { # jar path json
  curl -sS -f -b "$1" -c "$1" -H 'Content-Type: application/json' -d "$3" "$BASE_URL$2"
}
get() { # jar path
  curl -sS -f -b "$1" "$BASE_URL$2"
}

HOST_JAR="$TMP/host.jar"
GUEST_JAR="$TMP/guest.jar"

start_server
echo "base: $BASE_URL (db: $DB_PATH)"

create="$(post "$HOST_JAR" /api/rooms '{"name":"Аня"}')"
code="$(jq -r '.room.code' <<<"$create")"
version="$(jq -r '.room.version' <<<"$create")"
game_id="$(jq -r '.games[0].id' <<<"$create")"
echo "room: $code"

post "$GUEST_JAR" "/api/rooms/$code/join" '{"name":"Боря"}' >/dev/null
version="$(get "$HOST_JAR" "/api/rooms/$code" | jq -r '.room.version')"
post "$HOST_JAR" "/api/rooms/$code/game" \
  "{\"gameId\":\"$game_id\",\"expectedVersion\":$version,\"commandId\":\"persist-game\"}" >/dev/null
post "$GUEST_JAR" "/api/rooms/$code/chat" '{"text":"до рестарта"}' >/dev/null

before="$(get "$HOST_JAR" "/api/rooms/$code")"
echo "before: $(jq -r '.room | "v\(.version) seq\(.seq) game=\(.gameId)"' <<<"$before")"

stop_server
echo "server stopped"
start_server
echo "server restarted"

after="$(get "$HOST_JAR" "/api/rooms/$code")"
game_after="$(jq -r '.room.gameId // ""' <<<"$after")"
players_after="$(jq -r '.room.participants | length' <<<"$after")"
chat_after="$(jq -r '.room.chatMessages[-1].text // ""' <<<"$after")"
version_before="$(jq -r '.room.version' <<<"$before")"
version_after="$(jq -r '.room.version' <<<"$after")"
statuses="$(jq -r '[.room.participants[].status] | join(",")' <<<"$after")"

[ "$game_after" = "$game_id" ] || { echo "FAIL: game lost ($game_after)" >&2; exit 1; }
[ "$players_after" -eq 2 ] || { echo "FAIL: participants lost ($players_after)" >&2; exit 1; }
[ "$chat_after" = "до рестарта" ] || { echo "FAIL: chat lost ($chat_after)" >&2; exit 1; }
[ "$version_after" -ge "$version_before" ] || { echo "FAIL: version regressed" >&2; exit 1; }

echo "after: v$version_after participants=$players_after game=$game_after statuses=$statuses"
echo "RESULT: room_survived_restart=1 chat_survived=1 game_survived=1"
