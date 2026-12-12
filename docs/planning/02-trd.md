# 02 — TRD: технические требования

| | |
|---|---|
| **Версия** | v0.1 |
| **Дата** | 2026-12-12 |
| **Связанные документы** | [`01-prd.md`](./01-prd.md), [`04-database-design.md`](./04-database-design.md) |
| **Принцип** | один процесс, один порт, ноль внешних зависимостей в рантайме |

> **Статус 12.12.2026, 20:00:** UI пересобран на реальном API/SSE (v0.3) и снова живёт в `web/`
> по [`docs/design/ui-reference.md`](../design/ui-reference.md). CI снова проверяет `backend` +
> `frontend`, сервер отдаёт SPA. Разделы ниже актуальны; прототип — в git-теге `ui-prototype-20261212`.

---

## 1. Стек и версии

| Слой | Выбор | Версия (фиксируется) | Почему |
|---|---|---|---|
| Бэкенд | **Go**, только stdlib (`net/http`, `encoding/json`, `log/slog`, `embed`) | **1.23+** (`go 1.23` в `go.mod`) | Ноль сторонних зависимостей → воспроизводимость; встроенный роутер с методами и path-параметрами (1.22+); трейсы гонок через `-race` |
| Транспорт «сервер→клиент» | **SSE** (`text/event-stream`) | HTTP/1.1 | Авто-reconnect и `Last-Event-ID` из коробки — это и есть механизм восстановления |
| Транспорт «клиент→сервер» | **POST JSON** | — | Команды редкие (ready/game/launch), двусторонний канал не нужен |
| Фронтенд | **Vue 3** (`<script setup>`) + **Vite** + **TypeScript** | Vue 3.5.47, Vite 8.4.2, TS 5.9.3 | Быстрый старт, реактивность без ручного DOM, strict TS |
| Сборка фронта | Node.js **22 LTS**, `pnpm` 12 | lock-файл `web/pnpm-lock.yaml` | Требование брифа: lock-файл для Node |
| E2E | Playwright (Chromium) | 1.49 | Два контекста + `context.setOffline(true)` |
| Прод-контур | **Caddy 2.8+**, systemd, Ubuntu 24.04 LTS, VPS | Caddy 2.8 | Автоматический HTTPS (ACME), HTTP/2, SSE без буферизации (`flush_interval -1`) |
| CI/CD | **GitHub Actions**, `gh` CLI | — | PR-гейты + автодеплой по merge в `main`, без ручных сборок |
| Браузер | Chrome 140+ / Яндекс Браузер 25+ | — | Требование брифа |

Правила фиксации версий: `go.mod` + `go.sum`, `package.json` с точными версиями (без `^`),
`pnpm-lock.yaml`, `playwright.config.ts` с `channel: "chromium"`. Версия Go пишется в README.

> Запрещено добавлять Go-зависимости без явного решения команды: любая библиотека должна заменить
> ≥ 100 строк собственного кода. Ожидаемый итог — `require` пуст.

## 2. Архитектура

```mermaid
flowchart LR
  subgraph A["Браузер A — хост"]
    VA["Vue 3 SPA<br/>EventSource + fetch"]
  end
  subgraph B["Браузер B — инкогнито"]
    VB["Vue 3 SPA<br/>EventSource + fetch"]
  end

  subgraph S["Go-бинарник :8080"]
    ST["static<br/>//go:embed dist"]
    API["httpapi<br/>REST + SSE hub"]
    RM["room.Manager<br/>map[code]*Room + mutex"]
    EV["ring buffer<br/>events[256]"]
    CAT["catalog<br/>3 игры, JSON в коде"]
  end

  EXT["Страницы игр<br/>yandex.ru/games/app/..."]

  VA -- "POST /api/... команды" --> API
  API -- "event-stream" --> VA
  VB -- "POST /api/... команды" --> API
  API -- "event-stream" --> VB
  API --> RM
  RM --> EV
  API --> CAT
  VA -. "window.open по клику" .-> EXT
  VB -. "CTA «Открыть игру»" .-> EXT
```

**Ключевое свойство:** состояние живёт только в памяти процесса. Браузер — тонкий клиент,
который не хранит истину, а отображает снапшот + поток событий.

## 3. Компоненты и ответственность

| Пакет | Ответственность | Запрещено |
|---|---|---|
| `cmd/server` | парсинг флагов/env, сборка зависимостей, `http.Server`, graceful shutdown по SIGINT/SIGTERM | бизнес-логика |
| `internal/room` | домен: `Room`, `Participant`, инварианты, версии, идемпотентность, журнал, передача хоста | знание про HTTP, JSON-теги транспорта |
| `internal/httpapi` | роутинг, cookie, валидация DTO, маппинг ошибок в HTTP, SSE-hub | прямые мутации полей комнаты в обход методов |
| `internal/catalog` | статический каталог игр (`games.json` через `//go:embed`) | сетевые вызовы |
| `web/` | Vue SPA: экраны, composables, API-клиент | бизнес-правила (только отображение + валидация формы) |

## 4. HTTP API

Базовый префикс `/api`. Все ответы — JSON, кроме SSE. Тело запроса ≤ 4 КБ.

| Метод | Путь | Тело | Успех | Ошибки |
|---|---|---|---|---|
| `POST` | `/api/rooms` | `{ "name": string }` | `201` снапшот + `Set-Cookie: pid` | `400 bad_request`, `429 rate_limited` |
| `POST` | `/api/rooms/{code}/join` | `{ "name": string }` | `200` снапшот + `Set-Cookie` (если нет `pid`) | `400`, `404 room_not_found`, `409 room_full`, `429` |
| `GET` | `/api/rooms/{code}` | — | `200` снапшот | `404` |
| `GET` | `/api/rooms/{code}/events` | — | `200 text/event-stream` | `401`, `403 forbidden_not_member`, `404` |
| `POST` | `/api/rooms/{code}/game` | `{ "gameId", "expectedVersion", "commandId" }` | `200 { "version", "seq" }` | `400`, `403 forbidden_not_host`, `404 game_not_found`, `409 stale_version`, `429` |
| `POST` | `/api/rooms/{code}/ready` | `{ "ready": bool, "commandId" }` | `200 { "seq" }` | `401`, `403 not_member`, `429` |
| `POST` | `/api/rooms/{code}/launch` | `{ "expectedVersion", "commandId" }` | `200 { "launchId", "gameUrl", "seq" }` | `403 forbidden_not_host`, `409 stale_version`, `409 not_all_ready`, `429` |
| `POST` | `/api/rooms/{code}/leave` | `{ "commandId" }` | `204` | `401`, `404` |
| `GET` | `/api/rooms/{code}/log` | `?limit=100` | `200 { "events": [...] }` | `404` |
| `GET` | `/api/catalog` | — | `200 { "games": [...] }` | — |
| `GET` | `/api/healthz` | — | `200 { "ok": true, "uptime": "..." }` | — |

### Снапшот (единый формат)

```json
{
  "room": {
    "code": "K7M2QX9P",
    "version": 7,
    "hostPid": "3f1c...",
    "gameId": "dark-lands",
    "launch": { "launchId": "l-8c2a", "at": "2026-12-12T10:31:02.441Z" },
    "createdAt": "2026-12-12T10:20:11.002Z",
    "participants": [
      { "pid": "3f1c...", "name": "Аня", "ready": true, "status": "connected", "joinedAt": "..." },
      { "pid": "9ab2...", "name": "Боря", "ready": false, "status": "lost", "joinedAt": "..." }
    ]
  },
  "you": { "pid": "3f1c..." },
  "games": [ { "id": "dark-lands", "title": "Тёмные Земли", "genres": ["RPG"], "coverUrl": "...", "launchUrl": "..." } ],
  "seq": 42
}
```

`you.pid` — единственный способ для клиента понять, кто он (и, следовательно, хост ли он).
`seq` — точка отсечения для SSE: клиент открывает поток с `?lastEventId=42` (или заголовком
`Last-Event-ID`), если поток открывается после снапшота.

### Коды ошибок

| `code` | HTTP | Когда |
|---|---|---|
| `bad_request` | 400 | Невалидный JSON, имя пустое/длиннее 24 рун, неизвестный `gameId` в теле |
| `unauthorized` | 401 | Нет cookie `pid` там, где нужна личность |
| `forbidden_not_member` | 403 | `pid` не участник комнаты |
| `forbidden_not_host` | 403 | Не хост пытается менять игру или запускать |
| `room_not_found` | 404 | Нет комнаты с таким кодом (в т.ч. после рестарта сервера) |
| `room_full` | 409 | `MAX_PARTICIPANTS` достигнут |
| `stale_version` | 409 | `expectedVersion != room.version`; в ответе — актуальный снапшот |
| `not_all_ready` | 409 | Запуск при неготовых/отключённых участниках; в ответе — кто мешает |
| `rate_limited` | 429 | > `RATE_LIMIT_RPS` с одного `pid` (+ `Retry-After: 1`) |
| `internal` | 500 | Всё остальное; детали только в лог, не в тело |

Формат ошибки:

```json
{ "error": { "code": "stale_version", "message": "Версия комнаты устарела", "details": { "currentVersion": 9 }, "snapshot": { } } }
```

## 5. SSE-протокол

### Заголовки ответа

```
Content-Type: text/event-stream; charset=utf-8
Cache-Control: no-cache, no-transform
Connection: keep-alive
X-Accel-Buffering: no
```

Плюс `http.NewResponseController(w).Flush()` после каждого кадра и `SetWriteDeadline` на каждый write.
`Connection: keep-alive` при HTTP/1.1; никаких `Content-Length`.

### Кадры

```
id: 43
event: ready_changed
data: {"seq":43,"ts":"2026-12-12T10:31:02.441Z","version":7,"pid":"9ab2...","ready":true}

: ping
```

| `event` | Payload | Когда |
|---|---|---|
| `snapshot` | `{room, you, games, seq, reset}` | Первое событие потока; `reset=true` — журнал не догнать, состояние заменяется целиком |
| `participant_joined` | `{seq, ts, participant}` | Вход нового участника / повторный вход (обновление имени) |
| `participant_left` | `{seq, ts, pid}` | Явный `leave` |
| `status_changed` | `{seq, ts, pid, status}` | `connected` ↔ `lost` |
| `ready_changed` | `{seq, ts, pid, ready, version}` | Переключение готовности |
| `game_changed` | `{seq, ts, gameId, version, actorPid}` | Хост сменил игру (ready сброшен) |
| `host_changed` | `{seq, ts, hostPid, prevHostPid}` | Передача роли |
| `launched` | `{seq, ts, launchId, gameUrl, version}` | Успешный запуск |

`ping` — SSE-комментарий (`: ping\n\n`), не событие: в журнал не пишется, `id` не двигает.

### Восстановление

1. Клиент грузит `GET /api/rooms/{code}` → получает `seq = N` и снапшот.
2. Открывает `GET /api/rooms/{code}/events?lastEventId=N`.
3. Сервер проверяет: есть ли `N` в ring-buffer? Если да — проигрывает `N+1..seq` и подписывает.
   Если `N` старше буфера или `0` — отправляет `snapshot` с `reset: true`.
4. Внутри жизни одного `EventSource` браузер сам переподключается и передаёт `Last-Event-ID`;
   переподключение настраивается полем `retry: 800`.

Гарантия: **at-least-once** доставка событий, дедупликация по `seq` на клиенте
(применять событие только если `seq > lastAppliedSeq`).

### Лимиты

- 6 SSE-соединений на origin в HTTP/1.1 → локально 2 вкладки безопасны, больше 6 одновременных
  вкладок в одном браузере не поддерживается (осознанное ограничение, пишем в README).
  В проде через HTTPS работает HTTP/2: лимит — 100 потоков на соединение, ограничение снимается.
- Один `pid` может иметь несколько потоков (например, случайно открыли две вкладки): все получают
  события, `status=connected`, пока жив хотя бы один.

## 6. Модель конкурентности

| Правило | Реализация |
|---|---|
| Одна комната — один мьютекс | `Room.mu sync.Mutex`; вся мутация и чтение состояния — под ним |
| **Никакого I/O под мьютексом** | Под локом только вычисление нового состояния + неблокирующая отправка в каналы клиентов |
| Медленный клиент | `chan []byte` ёмкостью 64; `select { case ch <- frame: default: drop }` → закрыть поток, клиент догонит по `Last-Event-ID` |
| Порядок событий | `seq` инкрементируется под мьютексом в момент мутации; кадр собирается уже с `seq` |
| Идемпотентность | LRU `commandId → {httpStatus, body, seq}` на участника, 64 записи; дубликат → сохранённый ответ, без мутации и без broadcast; в журнал пишется `duplicate_ignored` |
| Гонки по игре | `expectedVersion`; проверка и мутация в одной критической секции |
| Передача хоста | Внутри той же мутации, что переводит хоста в `lost`; выбирается min `joinedAt` среди `connected` |
| Менеджер комнат | `sync.RWMutex` только на `map[code]*Room`; операции с комнатой — после получения указателя |

## 7. Тайминги и лимиты

| Параметр | Значение | Обоснование |
|---|---|---|
| Heartbeat `ping` | 10 с | Быстро ловим мёртвый TCP, дёшево для 8 клиентов |
| `SetWriteDeadline` | 20 с | Мёртвый клиент не держит горутину |
| `retry:` для EventSource | 800 мс | Восстановление < 1 с при живом сервере |
| Клиентский порог `stale` | 25 с без событий | Визуальный `lost`, если сервер молчит |
| Реакция на `navigator.offline` | мгновенно | Баннер `lost` без ожидания таймаута |
| `ROOM_TTL` | 6 ч с последней активности | GC раз в 10 минут; на демо не срабатывает |
| `MAX_PARTICIPANTS` | 8 | Модель generic, демо на 2 |
| `RATE_LIMIT_RPS` | 20 на `pid` (token bucket, burst 40) | Защита от флуда и залипшей кнопки |
| Max body | 4 КБ | Команды крошечные |
| `http.Server.WriteTimeout` | **0** (явно) | SSE — долгоживущий ответ; глобальный write timeout рвёт поток. Вместо него — `SetWriteDeadline(20s)` на каждый кадр |
| `ReadHeaderTimeout` / `IdleTimeout` | 5 с / 120 с | Защита от slowloris на публичном стенде |
| `ROOMS_PER_HOUR_PER_IP` | 30 | Защита публичного стенда от генерации мусорных комнат |
| Caddy `flush_interval` | `-1` | Принудительный flush SSE, иначе события копятся в буфере прокси |
| Пауза между Launch | не ограничена, идемпотентность по `commandId` + `launchId` | — |

## 8. Безопасность и приватность

- **Идентичность:** cookie `pid` = 32 случайных байта (`crypto/rand`, base64url), `HttpOnly`,
  `SameSite=Lax`, `Path=/`. Локально `Secure=false`, в проде `Secure=true` (флаг `COOKIE_SECURE`,
  за TLS это обязательно — иначе браузер молча не сохранит cookie). `pid` — capability:
  кто знает `pid`, тот и участник, поэтому `pid` не логируется.
- **Комнаты:** код — 8 символов Crockford base32 (без `I/L/O/U`), 40 бит энтропии. Код комнаты —
  единственный «секрет» доступа; перебор ограничен rate-limit'ом, лимитом комнат на IP и тем,
  что ценной информации в комнате нет.
- **Данные:** только имя (≤ 24 рун, обрезаются пробелы и управляющие символы) и выбор игры.
  Никаких email, телефонов, IP в состоянии (IP только в логах в усечённом виде — не пишем вовсе).
- **XSS:** Vue экранирует интерполяции; `v-html` запрещён. Имя рендерится как текст.
- **CSRF:** `SameSite=Lax` + POST с `Content-Type: application/json` + проверка `Origin` на мутирующих
  запросах по allow-list `ALLOWED_ORIGINS` (локально — `http://127.0.0.1:8080`, в проде —
  `https://room.contestprod.ru`).
- **Сеть:** приложение всегда слушает `127.0.0.1:8080`; наружу смотрит только Caddy (443/80).
  `ufw`: разрешены 22/80/443, порт 8080 закрыт. `TRUST_PROXY=true` только когда запрос пришёл
  с loopback — иначе `X-Forwarded-For` игнорируется (нельзя подделать IP для rate-limit).
- **Публичный стенд:** лимит комнат на IP, rate-limit на `pid`, `404` без деталей, HSTS,
  `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin` (Caddy).
- **Приватность:** никакой телеметрии наружу; всё локально.

## 9. Наблюдаемость

- `slog` в JSON на stdout: `time`, `level`, `msg`, `room`, `pid`, `cmd`, `err`.
- Обязательные сообщения: `room.create`, `room.join`, `room.leave`, `host.transfer`,
  `cmd.game`, `cmd.ready`, `cmd.launch`, `cmd.rejected`, `dup.ignored`,
  `sse.open`, `sse.close`, `sse.drop`, `gc.room`.
- `GET /api/healthz` → `{ok, uptime, rooms, streams}` (счётчики — для демо и для жюри).
- Журнал событий комнаты (`/log` + панель UI) — основной артефакт доказательства.
- Клиентская метрика `recoveryMs` пишется в `console.info` и показывается в панели журнала
  («восстановлено за 640 мс») — её и озвучиваем на защите.

## 10. Деплой и конфигурация

### 10.1 Два контура

| Контур | Где | Зачем | Обязателен |
|---|---|---|---|
| **Локальный** | ноутбук, `http://127.0.0.1:8080` | Защита, офлайн, воспроизводимость для жюри | **да** |
| **Публичный** | VPS + домен + HTTPS (Caddy) | Демо по ссылке, два реальных устройства, «продукт, а не ноутбук» | stretch (Phase 5) |

Локальный контур — источник истины для DoD. Если на защите упадёт Wi-Fi, демо продолжается локально.

### 10.2 Топология публичного контура

```mermaid
flowchart LR
  GH["GitHub Actions<br/>vet + race + e2e"] -- "SSH: rsync + restart" --> VPS
  subgraph VPS["VPS — Ubuntu 24.04"]
    CADDY["Caddy :443/:80<br/>ACME, HTTP/2, flush_interval -1"]
    BIN["room.service<br/>127.0.0.1:8080"]
    ENVF["/etc/room/room.env"]
    CADDY --> BIN
    ENVF --> BIN
  end
  U1["Браузер A"] -- HTTPS --> CADDY
  U2["Браузер B"] -- HTTPS --> CADDY
  U1 -. "новая вкладка" .-> YG["yandex.ru/games"]
```

Схема деплоя: **build once → test → rsync бинарника → атомарная подмена → restart → healthcheck →
rollback при провале**. Никакой сборки на VPS.

### 10.3 Локальный запуск

```bash
make build     # pnpm --dir web build && cp -r web/dist internal/httpapi/dist && go build -o bin/room ./cmd/server
make run       # ./bin/room → http://127.0.0.1:8080
make test      # go vet ./... && go test -race ./... && pnpm --dir web exec playwright test
```

`make run` подхватывает `.env` (`-include .env` + `export` в Makefile), поэтому переменные не нужно
экспортировать вручную. `.env` в gitignore; шаблон — `.env.example`.

`//go:embed` не умеет брать файлы вне пакета, поэтому `web/dist` копируется в `internal/httpapi/dist`
перед `go build`. Это делает Makefile, а не человек.

### 10.4 Caddy (TLS, HTTP/2, SSE)

`deploy/Caddyfile` (домен подставляется из переменной окружения):

```caddyfile
{$ROOM_DOMAIN} {
	header {
		Strict-Transport-Security "max-age=31536000; includeSubDomains"
		X-Content-Type-Options "nosniff"
		Referrer-Policy "strict-origin-when-cross-origin"
	}
	reverse_proxy 127.0.0.1:8080 {
		flush_interval -1
	}
}
```

Почему Caddy, а не nginx:

- автоматический Let's Encrypt + продление без cron и certbot;
- `flush_interval -1` — SSE не буферизуется (у nginx нужно вручную `proxy_buffering off`,
  `proxy_cache off`, `proxy_read_timeout 1h`, `gzip off`);
- HTTP/2 из коробки → 100 потоков на соединение вместо 6;
- `gzip/zstd` **не включаем**: сжатие потока событий может задержать кадры, а статика и так минифицирована.

### 10.5 systemd

`deploy/room.service`:

```ini
[Unit]
Description=Game room server
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=room
Group=room
WorkingDirectory=/opt/room
EnvironmentFile=/etc/room/room.env
ExecStart=/opt/room/bin/room
Restart=always
RestartSec=2
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
LimitNOFILE=4096

[Install]
WantedBy=multi-user.target
```

Процессу не нужна запись на диск: состояние в памяти, статика в бинарнике.

### 10.6 Переменные окружения

| Переменная | Локально | Прод | Смысл |
|---|---|---|---|
| `ADDR` | `127.0.0.1:8080` | `127.0.0.1:8080` | Всегда только loopback, наружу — Caddy |
| `LOG_LEVEL` | `info` | `info` | `debug` для отладки SSE |
| `MAX_PARTICIPANTS` | `8` | `8` | Лимит комнаты |
| `ROOM_TTL` | `6h` | `6h` | Время жизни неактивной комнаты |
| `SSE_HEARTBEAT` | `10s` | `10s` | Интервал `ping` |
| `RATE_LIMIT_RPS` | `20` | `20` | Лимит команд на `pid` |
| `ROOMS_PER_HOUR_PER_IP` | `1000` | `30` | Анти-абьюз публичного стенда |
| `COOKIE_SECURE` | `false` | **`true`** | Иначе браузер не сохранит cookie за HTTPS |
| `TRUST_PROXY` | `false` | **`true`** | Брать IP из `X-Forwarded-For` (только если запрос с loopback) |
| `ALLOWED_ORIGINS` | `http://127.0.0.1:8080,http://localhost:8080` | `https://{$ROOM_DOMAIN}` | Проверка `Origin` |

`.env.example` (коммитится, значения = локальные дефолты):

```dotenv
# Локальный контур
ADDR=127.0.0.1:8080
LOG_LEVEL=info

# Лимиты комнаты и тайминги
MAX_PARTICIPANTS=8
ROOM_TTL=6h
SSE_HEARTBEAT=10s
RATE_LIMIT_RPS=20
ROOMS_PER_HOUR_PER_IP=1000

# Cookie, CSRF, прокси
COOKIE_SECURE=false
TRUST_PROXY=false
ALLOWED_ORIGINS=http://127.0.0.1:8080,http://localhost:8080
```

Прод-значения живут **не в репозитории**, а в `/etc/room/room.env` на VPS (создаётся при первичной
настройке, §10.8).

### 10.7 GitHub Actions (CI/CD)

`.github/workflows/ci.yml` — reusable, вызывается на PR и из деплоя:

```yaml
name: ci
on:
  pull_request:
  push: { branches: [main] }
  workflow_call:
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.23", cache: true }
      - uses: pnpm/action-setup@v4
        with: { version: 9 }
      - uses: actions/setup-node@v4
        with: { node-version: 22, cache: pnpm, cache-dependency-path: web/pnpm-lock.yaml }
      - run: go vet ./...
      - run: go test -race ./...
      - run: pnpm --dir web install --frozen-lockfile
      - run: pnpm --dir web build
      - run: cp -r web/dist internal/httpapi/dist && go build -o bin/room ./cmd/server
      - run: pnpm --dir web exec playwright install --with-deps chromium
      - run: pnpm --dir web exec playwright test
```

> E2E в CI рассчитывает на `webServer` в `playwright.config.ts`: Playwright сам запускает
> `../bin/room` на 8080 и ждёт `/api/healthz`. Локально — `pnpm exec playwright test` при уже
> запущенном сервере (или через тот же `webServer`, `reuseExistingServer: true`).

`.github/workflows/deploy.yml` — только на `main`, после зелёного CI:

```yaml
name: deploy
on:
  push: { branches: [main] }
  workflow_dispatch:
concurrency: { group: production, cancel-in-progress: false }
jobs:
  ci:
    uses: ./.github/workflows/ci.yml
  deploy:
    needs: ci
    runs-on: ubuntu-latest
    environment: production
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.23" }
      - uses: pnpm/action-setup@v4
        with: { version: 9 }
      - uses: actions/setup-node@v4
        with: { node-version: 22 }
      - run: pnpm --dir web install --frozen-lockfile && pnpm --dir web build
      - run: cp -r web/dist internal/httpapi/dist && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o bin/room ./cmd/server
      - name: SSH agent
        run: |
          mkdir -p ~/.ssh && echo "${{ secrets.VPS_SSH_KEY }}" > ~/.ssh/id_ed25519
          chmod 600 ~/.ssh/id_ed25519
          echo "${{ secrets.VPS_KNOWN_HOSTS }}" > ~/.ssh/known_hosts
      - name: Upload and activate
        run: |
          rsync -az --delete bin/room deploy/room.service deploy/Caddyfile deploy/remote.sh \
            "${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}:/tmp/room-deploy/"
          ssh "${{ secrets.VPS_USER }}@${{ secrets.VPS_HOST }}" \
            "sudo /usr/local/bin/room-deploy /tmp/room-deploy"
      - name: Smoke test
        run: |
          for i in $(seq 1 20); do
            curl -fsS "https://${{ vars.ROOM_DOMAIN }}/api/healthz" && exit 0
            sleep 1
          done
          exit 1
```

Секреты и переменные:

| Имя | Тип | Значение |
|---|---|---|
| `VPS_HOST` | secret | IP/хост VPS |
| `VPS_USER` | secret | `deploy` (не root) |
| `VPS_SSH_KEY` | secret | приватный ed25519-ключ, только для деплоя |
| `VPS_KNOWN_HOSTS` | secret | `ssh-keyscan` хоста, защита от MITM |
| `ROOM_DOMAIN` | variable | `room.contestprod.ru` |

`deploy/remote.sh` (запускается через `sudo`, единственная разрешённая sudo-команда):

1. бэкап текущего бинарника в `/opt/room/bin/room.prev`;
2. подмена `room.new → room`;
3. подстановка `ROOM_DOMAIN` в `Caddyfile` через `envsubst`, установка `room.service`,
   `caddy validate --config`;
4. `systemctl restart room && systemctl reload caddy`;
5. healthcheck `curl -fsS http://127.0.0.1:8080/api/healthz` (10 попыток);
6. при провале — откат на `room.prev`, restart, `exit 1` (job краснеет).

Правила:

- **Деплой = рестарт = потеря комнат.** Не деплоить во время демо; за 60 минут до защиты —
  freeze `main`, тег `demo-YYYYMMDD`.
- `main` защищён: PR + зелёный CI + 1 approve. Прямой push запрещён даже админам.
- Секреты не попадают в логи: SSH-ключ пишется в файл, не в `-v`; `set -x` в remote.sh запрещён.
- Окружение `production` в GitHub можно пометить required reviewer — деплой станет ручным
  подтверждением, не меняя workflow.

### 10.8 Первичная настройка VPS (один раз, вручную)

1. DNS: `A`-запись `room.contestprod.ru` → `195.2.80.245`, TTL 300 (создана, DNS-only — Cloudflare proxy выключен).
2. `ufw allow 22,80,443/tcp && ufw enable`.
3. Пользователь `room` (без shell) и `deploy` (sudo только на `/usr/local/bin/room-deploy`).
4. `/opt/room/bin`, `/etc/room`; `room.env` из прод-значений §10.6.
5. Установка Caddy (официальный репозиторий), `systemctl enable caddy room`.
6. Первый деплой — merge в `main`; Caddy сам получит сертификат после появления DNS.

Внешние сервисы: **нет** (кроме Let's Encrypt ACME и GitHub). Скачивание моделей: **нет**.
Платные API: **нет**. Единственная внешняя зависимость — открытие публичных страниц игр Яндекс Игр.

## 11. Тестовая стратегия (DoD «средний»)

| Уровень | Что покрываем | Инструмент |
|---|---|---|
| Unit | Инварианты комнаты: смена игры сбрасывает ready, передача хоста, идемпотентность, `stale_version`, launch-условия | `go test ./internal/room` |
| Integration | HTTP: cookie, join, снапшот, SSE-реплей по `Last-Event-ID`, `reset` при промахе буфера, 403/409 | `httptest` + `httptest.NewServer` |
| Race | Параллельные POST на одну комнату | `go test -race ./...` |
| E2E | Happy path: два контекста, создание, join, выбор игры, ready×2, launch | Playwright |
| Ручной | Offline→online, F5, двойной клик, отвал хоста, popup | Чек-лист в README + демо-скрипт |
| CI | Все уровни выше на каждый PR и push в `main` | GitHub Actions (`ci.yml`) |
| Прод-smoke | `/api/healthz` 200 и одно SSE-событие после деплоя | `deploy.yml`, шаг smoke test |

E2E-тест offline формально не обязателен (DoD средний), но `context.setOffline(true)` добавляется
как stretch-задача `T4.3`, если останется время.

## 12. Производительность и ресурсы

| Показатель | Оценка | Как проверяли |
|---|---|---|
| Память процесса | ~15–25 МБ + ~5 МБ на 100 комнат (журнал 256×~200 Б) | `runtime.MemStats` в `/healthz` |
| Горутины | 1 на поток + GC + сервер | `pprof` не подключаем (не нужно) |
| Задержка broadcast | < 5 мс локально | `ts` события vs время получения |
| CPU в простое | ~0% | — |
| Нагрузка демо | 2 клиента, 1 комната | — |

Ограничение по железу из брифа: 8 ГБ RAM, GPU не нужен — с запасом.

## 13. Явные ограничения v0.1

1. Состояние только в памяти: рестарт сервера (в том числе деплой) = потеря комнат (`404` + empty state).
   Восстановление — R2.
2. Одна нода, без sticky sessions и Redis. Публичный контур не рассчитан на нагрузку больше демо.
3. HTTPS терминируется Caddy; приложение TLS не умеет и слушает только loopback.
4. Синхронизации внутри игры нет: открываем одну и ту же страницу, но партии не связываем.
5. Попап у гостя может быть заблокирован → CTA-кнопка вместо авто-открытия.
6. Локально — 6 SSE-соединений на origin (HTTP/1.1); публично HTTP/2 снимает лимит.
7. Два окна одного браузера = один участник (общая cookie). Демо — окно + инкогнито.

## 14. Соответствие критериям жюри

| Критерий (баллы) | Чем закрываем |
|---|---|
| Путь до запуска — до 35 | Один клик на создание, ссылка с кодом, 2 клика ready, 1 клик launch |
| Надёжность — до 30 | `seq` + `Last-Event-ID` реплей, `commandId` LRU, `expectedVersion`, `-race`, журнал сбоев |
| Понятность — до 20 | Статусы цветом + текстом, «следующее действие», баннер потери связи, панель журнала |
| Совместный старт — до 15 | Явные правила хоста/ready в UI и в этом документе; сценарий воспроизводим по README |
