#!/usr/bin/env bash
# Устанавливается на VPS как /usr/local/bin/room-deploy и запускается через sudo.
# Атомарная подмена бинарника + healthcheck + rollback.
set -euo pipefail

SRC="${1:-/tmp/room-deploy}"
test -f "$SRC/room"

install -m 755 "$SRC/room" /opt/room/bin/room.new
if [ -f /opt/room/bin/room ]; then
  cp -a /opt/room/bin/room /opt/room/bin/room.prev
fi
mv /opt/room/bin/room.new /opt/room/bin/room

systemctl restart room
for _ in $(seq 1 10); do
  if curl -fsS http://127.0.0.1:8080/api/healthz >/dev/null 2>&1; then
    echo "deploy ok"
    exit 0
  fi
  sleep 1
done

echo "healthcheck failed, rollback" >&2
if [ -f /opt/room/bin/room.prev ]; then
  cp -a /opt/room/bin/room.prev /opt/room/bin/room
  systemctl restart room
fi
exit 1
