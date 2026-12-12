# deploy/ — VPS runbook

Контур: **Caddy 2.11 (HTTPS, HTTP/2) → room.service (127.0.0.1:8080) → Go-бинарник со встроенным SPA**.
ОС: Ubuntu 26.04, x86_64. Домен: `room.contestprod.ru` (DNS-only, Cloudflare proxy выключен).

> **Важно:** GitHub Actions заливает только бинарник и вызывает `room-deploy`. Caddy, unit,
> sudo-скрипт и пользователи ставятся по этому runbook вручную. При пересоздании VPS — повторить.

## Файлы

| Файл | Куда |
|---|---|
| `Caddyfile` | `/etc/caddy/Caddyfile` (подставить `{$ROOM_DOMAIN}` через `envsubst`) |
| `room.service` | `/etc/systemd/system/room.service` |
| `remote.sh` | `/usr/local/bin/room-deploy` (root, `755`) |

## Первичная настройка

```bash
# пользователь приложения
useradd --system --no-create-home --shell /usr/sbin/nologin room

# deploy-пользователь + ключ (публичную часть добавить в authorized_keys)
useradd -m -s /bin/bash deploy
install -d -m 700 -o deploy -g deploy /home/deploy/.ssh

# каталоги
install -d /opt/room/bin /etc/room

# Caddy (статический бинарник)
curl -fsSL "https://caddyserver.com/api/download?os=linux&arch=amd64" -o /usr/local/bin/caddy
chmod 755 /usr/local/bin/caddy
install -d -o caddy -g caddy /var/lib/caddy /var/log/caddy
```

`/etc/room/room.env` (прод):

```dotenv
ADDR=127.0.0.1:8080
LOG_LEVEL=info
MAX_PARTICIPANTS=8
ROOM_TTL=6h
RATE_LIMIT_RPS=20
COOKIE_SECURE=true
ALLOWED_ORIGINS=https://room.contestprod.ru
```

`sudoers` (единственная разрешённая команда):

```text
deploy ALL=(root) NOPASSWD: /usr/local/bin/room-deploy
```

```bash
systemctl daemon-reload
systemctl enable --now room caddy
```

## GitHub Actions secrets

| Имя | Значение |
|---|---|
| `VPS_HOST` | IP/хост |
| `VPS_USER` | `deploy` |
| `VPS_SSH_KEY` | приватный ed25519, только для деплоя |
| `VPS_KNOWN_HOSTS` | `ssh-keyscan -H <host>` |
| variable `ROOM_DOMAIN` | `room.contestprod.ru` |

## Деплой и rollback

```bash
# workflow делает:
rsync -az --delete bin/room deploy@host:/tmp/room-deploy/
ssh deploy@host 'sudo /usr/local/bin/room-deploy /tmp/room-deploy'
```

`room-deploy` кладёт предыдущий бинарник в `room.prev`, рестартит сервис, 10 с ждёт
`/api/healthz`, при ошибке возвращает `room.prev` и завершает job с ошибкой.

## Проверки

```bash
curl -fsS https://room.contestprod.ru/api/healthz
curl -fsS https://room.contestprod.ru/api/catalog | jq '.games | length'
BASE_URL=https://room.contestprod.ru ../scripts/verify.sh
```

## Ограничения

- Рестарт сервиса теряет комнаты (состояние в памяти).
- Одна нода, без HA/бэкапов.
- Пароль root/старый Cloudflare-токен после bootstrap не нужны: ключ деплоя отдельный,
  token можно отозвать; `PasswordAuthentication` на VPS стоит выключить.
