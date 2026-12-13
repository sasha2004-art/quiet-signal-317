# 02 — TRD: технические требования

| | |
|---|---|
| **Версия** | v0.5 |
| **Дата** | 2026-12-12 |
| **Связанные документы** | [`01-prd.md`](./01-prd.md), [`04-database-design.md`](./04-database-design.md) |
| **Принцип** | один процесс, один порт, ноль внешних зависимостей в рантайме |

> **Статус v0.5.0 (12.12.2026, 21:15):** backend, UI и деплой работают; 4 Playwright-теста
> (2 контекста, F5, host transfer, offline) зелёные в CI. Актуальные workflow и версии —
> в `.github/workflows/` и `web/package.json`; документ описывает принципы, а не копию YAML.
>
> **Отклонения реализации от раннего дизайна:**
> - SSE `data` для доменных событий содержит **полный event** (`seq/ts/type/actorPid/version/payload`),
>   а не только payload;
> - смена игры **сбрасывает** `launch` и ready (новая игра = новая сессия);
> - `ROOMS_PER_HOUR_PER_IP` и `TRUST_PROXY` **не реализованы** (зарезервированы; IP-лимита нет);
> - `/api/rooms/{code}/log` требует cookie, но не проверяет членство в комнате;
> - `POST /leave` принимает `commandId`, но не использует его для идемпотентности;
> - рестарт сервера по-прежнему теряет комнаты (вне MVP).

---

## 1. Стек и версии

| Слой | Выбор | Версия (фиксируется) | Почему |
|---|---|---|---|
| Бэкенд | **Go**, только stdlib (`net/http`, `encoding/json`, `log/slog`, `embed`) | **1.23+** (`go 1.23` в `go.mod`) | Ноль сторонних зависимостей → воспроизводимость; встроенный роутер с методами и path-параметрами (1.22+); трейсы гонок через `-race` |
| Транспорт «сервер→клиент» | **SSE** (`text/event-stream`) | HTTP/1.1 | Авто-reconnect и `Last-Event-ID` из коробки — это и есть механизм восстановления |
| Транспорт «клиент→сервер» | **POST JSON** | — | Команды редкие (ready/game/launch), двусторонний канал не нужен |
| Фронтенд | **Vue 3** (`<script setup>`) + **Vite** + **TypeScript** | Vue 3.5.47, Vite 8.4.2, TS 5.9.3 | Быстрый старт, реактивность без ручного DOM, strict TS |
| Сборка фронта | Node.js **22 LTS**, `pnpm` 12 | lock-файл `web/pnpm-lock.yaml` | Требование брифа: lock-файл для Node |
| E2E | Playwright (Chromium) | 1.66.0 | Два контекста + `context.setOffline(true)` |
| Прод-контур | **Caddy 2.11.9**, systemd, Ubuntu 26.04 LTS, VPS | Caddy 2.11.9 | Автоматический HTTPS (ACME), HTTP/2, SSE без буферизации (`flush_interval -1`) |
| CI/CD | **GitHub Actions**, `gh` CLI | — | PR-гейты + автодеплой по merge в `main`, без ручных сборок |
| Браузер | Chrome/Chromium 160 (Playwright), Яндекс Браузер 25+ | — | Требование брифа |

Правила фиксации версий: `go.mod` (при появлении зависимостей — `go.sum`), `package.json`
с точными версиями, `pnpm-lock.yaml`. Версия Go пишется в README.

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
| `POST` | `/api/rooms/{code}/vote` | `{ "gameId", "commandId" }` | `200 { "seq" }` | `400`, `403 not_member`, `429` |
| `POST` | `/api/rooms/{code}/launch` | `{ "expectedVersion", "commandId" }` | `200 { "launchId", "gameUrl", "seq" }` | `403 forbidden_not_host`, `409 stale_version`, `409 not_all_ready`, `429` |
| `POST` | `/api/rooms/{code}/leave` | `{ "commandId" }` | `204` | `401`, `404` |
| `POST` | `/api/rooms/{code}/kick` | `{ "pid" }` | `204` | `403 forbidden_not_host`, `409 cannot_kick_self` |
| `POST` | `/api/rooms/{code}/transfer-host` | `{ "pid" }` | `204` | `403 forbidden_not_host`, `409 not_connected` |
| `GET` | `/api/rooms/mine` | — | `200 { "rooms": [...] }` | — |
| `GET` | `/api/rooms/{code}/log` | `?limit=100` | `200 { "events": [...] }` | `404` |
| `GET` | `/api/catalog` | — | `200 { "games": [...] }` | — |
| `GET` | `/api/auth/yandex` | `?returnTo=/...` | `302` на `oauth.yandex.ru` | `404 auth_disabled` |
| `GET` | `/api/auth/yandex/callback` | `?code&state` | `302` + `Set-Cookie: sid` | `404 auth_disabled` |
| `GET` | `/api/me` | — | `200 { "enabled", "authenticated", "account?" }` | — |
| `POST` | `/api/auth/logout` | — | `204` | `404 auth_disabled` |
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
  "you": {
    "pid": "3f1c...",
    "account": { "displayName": "Аня", "avatarUrl": "https://avatars.yandex.net/..." }
  },
  "games": [ { "id": "340749", "title": "Дыра.ио", "genres": ["Игры .io"], "coverUrl": "...", "launchUrl": "..." } ],
  "seq": 42
}
```

`you.pid` — единственный способ для клиента понять, кто он (и, следовательно, хост ли он).
`you.account` опционален и появляется только после входа через Яндекс ID (`AUTH_ENABLED=true`).
`seq` — точка отсечения для SSE: клиент открывает поток с `?lastEventId=42` (или заголовком
`Last-Event-ID`), если поток открывается после снапшота.

### Коды ошибок

| `code` | HTTP | Когда |
|---|---|---|
| `bad_request` | 400 | Невалидный JSON, имя пустое/длиннее 24 рун, неизвестный `gameId` в теле |
| `unauthorized` | 401 | Нет cookie `pid` там, где нужна личность |
| `forbidden_not_member` | 403 | `pid` не участник комнаты |
| `forbidden_not_host` | 403 | Не хост пытается менять игру или запускать |
| `forbidden_origin` | 403 | `Origin` не входит в `ALLOWED_ORIGINS` |
| `not_found` | 404 | Неизвестный `/api/*` маршрут |
| `room_not_found` | 404 | Нет комнаты с таким кодом (в т.ч. после рестарта сервера) |
| `room_full` | 409 | `MAX_PARTICIPANTS` достигнут |
| `stale_version` | 409 | `expectedVersion != room.version`; в ответе — актуальный снапшот |
| `not_all_ready` | 409 | Запуск при неготовых/отключённых участниках; в ответе — кто мешает |
| `not_connected` | 409 | `ready` от участника со статусом `lost` |
| `no_game` | 409 | Попытка launch без выбранной игры |
| `too_many_rooms` | 409 | У одного хоста уже 3 постоянные комнаты |
| `user_busy` | 409 | Получатель инвайта уже играет в другой комнате |
| `participant_connected` | 409 | Хост пытается освободить место участника, который в сети |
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

Доменные события отдают **полный event**: `seq/ts/type/actorPid/version/payload`.
Имя SSE-события дублирует `type`, `id` — `seq`.

```
id: 43
event: ready_changed
data: {"seq":43,"ts":"2026-12-12T10:31:02.441Z","type":"ready_changed","actorPid":"9ab2...","version":7,"payload":{"pid":"9ab2...","ready":true}}

: ping
```

Снапшот (только при `reset=true` или первом подключении с `after=0`):

```
id: 42
event: snapshot
data: {"room":{...},"you":{"pid":"..."},"games":[...],"seq":42,"reset":true}
```

| `event` | `payload` | Когда |
|---|---|---|
| `snapshot` | `{room, you, games, seq, reset}` (без обёртки payload) | Первое событие потока; `reset=true` — журнал не догнать |
| `participant_joined` | `{participant}` | Вход/повторный вход с обновлением имени |
| `participant_left` | `{pid}` | Явный `leave` |
| `status_changed` | `{pid, status}` | `connected` ↔ `lost` |
| `ready_changed` | `{pid, ready}` | Переключение готовности |
| `vote_changed` | `{pid, name, gameId}` | Голос за игру; `version` не меняет |
| `game_changed` | `{gameId, prevGameId}` | Хост сменил игру (ready и launch сброшены) |
| `host_changed` | `{hostPid, prevHostPid}` | Передача роли |
| `launched` | `{launchId, gameId, gameUrl, at}` | Успешный запуск |
| `duplicate_ignored` | `{commandId, command}` | Только журнал, без broadcast |
| `command_rejected` | `{commandId, command, error}` | Только журнал, без broadcast |

`ping` — SSE-комментарий (`: ping\n\n`), не событие: в журнал не пишется, `id` не двигает.

### Восстановление

1. Клиент получает снапшот из `POST /join` (или `GET /rooms/{code}`) → `seq = N`.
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
| Медленный клиент | `chan Event` ёмкостью 64; `select { case ch <- ev: default: drop }` → канал закрывается, клиент догонит по `Last-Event-ID` |
| Порядок событий | `seq` инкрементируется под мьютексом в момент мутации; кадр собирается уже с `seq` |
| Идемпотентность | LRU `commandId → CommandResult{seq,version,data}` на участника, 64 записи; дубликат → сохранённый ответ, без мутации и без broadcast; в журнал пишется `duplicate_ignored` |
| Гонки по игре | `expectedVersion`; проверка и мутация в одной критической секции |
| Передача хоста | Внутри той же мутации, что переводит хоста в `lost`; выбирается min `joinedAt` среди `connected` |
| Менеджер комнат | `sync.RWMutex` только на `map[code]*Room`; операции с комнатой — после получения указателя |

## 7. Тайминги и лимиты

| Параметр | Значение | Обоснование |
|---|---|---|
| Heartbeat `ping` | 10 с | Быстро ловим мёртвый TCP, дёшево для 8 клиентов |
| `SetWriteDeadline` | 20 с | Мёртвый клиент не держит горутину |
| `retry:` для EventSource | 800 мс | Восстановление < 1 с при живом сервере |
| Клиентский порог `stale` | не используется | Реакция на `offline`/`EventSource error` — мгновенно; отдельного таймера 25 с нет |
| Реакция на `navigator.offline` | мгновенно | `useRoom` закрывает поток, ставит `lost`, на `online` переподключается |
| `ROOM_TTL` | 6 ч с последней активности | GC раз в 10 минут; на демо не срабатывает |
| `MAX_PARTICIPANTS` | 8 | Модель generic, демо на 2 |
| `RATE_LIMIT_RPS` | 20 на `pid` (fixed window 1 с) | Защита от флуда и залипшей кнопки |
| Max body | 4 КБ | Команды крошечные |
| `http.Server.WriteTimeout` | **0** (явно) | SSE — долгоживущий ответ; глобальный write timeout рвёт поток. Вместо него — `SetWriteDeadline(20s)` на каждый кадр |
| `ReadHeaderTimeout` / `IdleTimeout` | 5 с / 120 с | Защита от slowloris на публичном стенде |
| `ROOMS_PER_HOUR_PER_IP` | не реализовано | Зарезервировано в `.env`, сервером не читается |
| Caddy `flush_interval` | `-1` | Принудительный flush SSE, иначе события копятся в буфере прокси |
| Пауза между Launch | не ограничена, идемпотентность по `commandId` + `launchId` | — |

## 8. Безопасность и приватность

- **Идентичность:** cookie `pid` = 32 случайных байта (`crypto/rand`, base64url), `HttpOnly`,
  `SameSite=Lax`, `Path=/`. Локально `Secure=false`, в проде `Secure=true` (флаг `COOKIE_SECURE`,
  за TLS это обязательно — иначе браузер молча не сохранит cookie). `pid` — capability:
  кто знает `pid`, тот и участник, поэтому `pid` не логируется.
- **Комнаты:** код — 8 символов Crockford base32 (без `I/L/O/U`), 40 бит энтропии. Код комнаты —
  единственный «секрет» доступа; перебор ограничен rate-limit'ом и тем, что ценной информации
  в комнате нет. Отдельного лимита комнат на IP нет — это backlog.
- **Данные:** только имя (≤ 24 рун, обрезаются пробелы и управляющие символы) и выбор игры.
  Никаких email, телефонов, IP в состоянии (IP только в логах в усечённом виде — не пишем вовсе).
- **XSS:** Vue экранирует интерполяции; `v-html` запрещён. Имя рендерится как текст.
- **CSRF:** `SameSite=Lax` + POST с `Content-Type: application/json` + проверка `Origin` на мутирующих
  запросах по allow-list `ALLOWED_ORIGINS` (локально — `http://127.0.0.1:8080`, в проде —
  `https://room.contestprod.ru`).
- **Сеть:** приложение всегда слушает `127.0.0.1:8080`; наружу смотрит только Caddy (443/80).
  `ufw`: разрешены 22/80/443, порт 8080 закрыт. `TRUST_PROXY` зарезервирован, но **не реализован**:
  IP клиента сейчас не используется (только rate-limit по `pid`).
- **Публичный стенд:** rate-limit на `pid`, `404` без деталей, HSTS,
  `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin` (Caddy).
  Лимита комнат на IP нет — backlog.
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
make build     # pnpm --dir web build + copy dist + go build
make run       # ./bin/room → http://127.0.0.1:8080
make test      # go vet ./... && go test -race ./...
make e2e       # Playwright: 2 контекста + offline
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
| `ROOMS_PER_HOUR_PER_IP` | `1000` | `30` | **Не реализовано** (reserved, server не читает) |
| `COOKIE_SECURE` | `false` | **`true`** | Иначе браузер не сохранит cookie за HTTPS |
| `TRUST_PROXY` | `false` | **`true`** | **Не реализовано** (reserved, server не читает) |
| `ALLOWED_ORIGINS` | `http://127.0.0.1:8080,http://localhost:8080` | `https://{$ROOM_DOMAIN}` | Проверка `Origin` |
| `CATALOG_SOURCE` | `yandex` | `yandex` | `static` — встроенный snapshot без сети |
| `YANDEX_CATALOG_MAX_GAMES` | `5` | `5` | Сколько игр отдавать в каталог (карусель UI) |
| `YANDEX_CATALOG_TAGS` | `177,957` | `177,957` | Сессионные теги: мультиплеер и кооперативные |
| `YANDEX_CATALOG_MAX_PAGES` | `2` | `2` | Страниц ленты на каждый тег |
| `YANDEX_CATALOG_MIN_RATINGS` | `0` | `0` | Минимум оценок у игры (0 — без фильтра) |
| `YANDEX_CATALOG_REFRESH` | `30m` | `30m` | `0` — один раз при старте; иначе периодический refresh |
| `DB_PATH` | `./data/quiet_signal.db` | `/var/lib/room/quiet_signal.db` | SQLite: комнаты, сессии входа, кэш каталога |
| `AUTH_ENABLED` | `false` | `true` | Включает вход через Яндекс ID |
| `YANDEX_OAUTH_CLIENT_ID` | — | из OAuth-приложения | Публичный идентификатор |
| `YANDEX_OAUTH_CLIENT_SECRET` | — | из OAuth-приложения | Секрет, только в env |
| `YANDEX_OAUTH_REDIRECT_URI` | `http://localhost:8080/api/auth/yandex/callback` | `https://{$ROOM_DOMAIN}/api/auth/yandex/callback` | Точный Redirect URI |
| `AUTH_SESSION_TTL` | `720h` | `720h` | Время жизни серверной сессии |
| `AUTH_PENDING_TTL` | `10m` | `10m` | Время жизни state/PKCE |

`.env.example` (коммитится, значения = локальные дефолты):

```dotenv
# Локальный контур
ADDR=127.0.0.1:8080
LOG_LEVEL=info

# Лимиты комнаты и тайминги
MAX_PARTICIPANTS=8
ROOM_TTL=6h
RATE_LIMIT_RPS=20

# Зарезервировано / НЕ реализовано (server не читает)
SSE_HEARTBEAT=10s
ROOMS_PER_HOUR_PER_IP=1000
TRUST_PROXY=false

# Cookie, CSRF
COOKIE_SECURE=false
ALLOWED_ORIGINS=http://127.0.0.1:8080,http://localhost:8080

# Каталог Яндекс Игр
CATALOG_SOURCE=yandex
YANDEX_CATALOG_TAGS=177,957
YANDEX_CATALOG_MAX_GAMES=5
YANDEX_CATALOG_REFRESH=30m

# Хранилище
DB_PATH=./data/quiet_signal.db

# Яндекс ID OAuth (секрет не коммитим)
AUTH_ENABLED=false
YANDEX_OAUTH_CLIENT_ID=
YANDEX_OAUTH_CLIENT_SECRET=
YANDEX_OAUTH_REDIRECT_URI=http://localhost:8080/api/auth/yandex/callback
```

Прод-значения живут **не в репозитории**, а в `/etc/room/room.env` на VPS (создаётся при первичной
настройке, §10.8).

### 10.7 GitHub Actions (CI/CD)

Актуальные workflow (не копируй из старых ревизий):

| Файл | Что делает |
|---|---|
| `.github/workflows/ci.yml` | `pull_request`, `push main`, `workflow_call`; job `backend` (`vet`/`test -race`/`build`) + job `frontend` (`pnpm install --frozen-lockfile`, `pnpm build`, Playwright 4 теста) |
| `.github/workflows/deploy.yml` | на `push main`: `needs: ci` → build frontend + Go binary → rsync → `sudo /usr/local/bin/room-deploy` → smoke `https://.../api/healthz` |

Секреты: `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`, `VPS_KNOWN_HOSTS`; variable `ROOM_DOMAIN`.
E2E использует `webServer` в `web/playwright.config.ts`: Playwright сам запускает `make build`
и `./bin/room`, ждёт `/api/healthz`.

### 10.8 Первичная настройка VPS (один раз, вручную)

1. DNS: `A`-запись `room.contestprod.ru` → `195.2.80.245`, TTL 300 (создана, DNS-only — Cloudflare proxy выключен).
2. `ufw allow 22,80,443/tcp && ufw enable`.
3. Пользователь `room` (без shell) и `deploy` (sudo только на `/usr/local/bin/room-deploy`).
4. `/opt/room/bin`, `/etc/room`; `room.env` из прод-значений §10.6.
5. Caddy 2.11: статический бинарник `/usr/local/bin/caddy` + unit; `systemctl enable caddy room`.
6. Первый деплой — merge в `main`; Caddy сам получит сертификат после появления DNS.
   Ubuntu 26.04, x86_64. Полный runbook — [`deploy/README.md`](../../deploy/README.md).

Внешние сервисы: **нет** (кроме Let's Encrypt ACME и GitHub). Скачивание моделей: **нет**.
Платные API: **нет**. Единственная внешняя зависимость — открытие публичных страниц игр Яндекс Игр.

## 11. Тестовая стратегия (DoD «средний»)

| Уровень | Что покрываем | Инструмент |
|---|---|---|
| Unit | Инварианты комнаты: смена игры сбрасывает ready, передача хоста, идемпотентность, `stale_version`, launch-условия | `go test ./internal/room` |
| Integration | HTTP: cookie, join, снапшот, SSE-реплей по `Last-Event-ID`, `reset` при промахе буфера, 403/409 | `httptest` + `httptest.NewServer` |
| Race | Параллельные POST на одну комнату | `go test -race ./...` |
| E2E | 4 теста: happy path + F5, смена игры после launch, host transfer, offline→online | Playwright |
| Ручной | Повторный launch, room_full/404, отвал хоста по сети, popup | `docs/demo.md` + `scripts/verify.sh` |
| CI | backend + frontend + Playwright e2e на каждый PR | GitHub Actions (`ci.yml`) |
| Прод-smoke | `/api/healthz` 200 после деплоя | `deploy.yml`, шаг smoke test |

`scripts/verify.sh` проверяет 100 дублей, неизменность версии, повторный launch и совпадение
снапшотов. Запускать локально и на проде:
`BASE_URL=https://room.contestprod.ru ./scripts/verify.sh`.

## 12. Производительность и ресурсы

| Показатель | Оценка | Как проверяли |
|---|---|---|
| Память процесса | ~15–25 МБ + ~5 МБ на 100 комнат (журнал 256×~200 Б) | `runtime.MemStats` в `/healthz` |
| Горутины | 1 на поток + GC + сервер | `pprof` не подключаем (не нужно) |
| Задержка broadcast | < 5 мс локально | `ts` события vs время получения |
| CPU в простое | ~0% | — |
| Нагрузка демо | 2 клиента, 1 комната | — |

Ограничение по железу из брифа: 8 ГБ RAM, GPU не нужен — с запасом.

## 13. Явные ограничения v0.5

1. Комнаты, чат и входы Яндекс ID сохраняются в SQLite и восстанавливаются после рестарта.
   SSE-соединения рвутся: участники на время реконнекта видны как `lost`, `ready` сбрасывается.
2. Одна нода, без sticky sessions и Redis. SQLite рассчитан на один процесс.
3. HTTPS терминируется Caddy; приложение TLS не умеет и слушает только loopback.
4. Синхронизации внутри игры нет: открываем одну и ту же страницу, но партии не связываем.
5. Попап у гостя может быть заблокирован → CTA-кнопка вместо авто-открытия.
6. Локально — 6 SSE-соединений на origin (HTTP/1.1); публично HTTP/2 снимает лимит.
7. Два окна одного браузера = один участник (общая cookie). Демо — окно + инкогнито.
8. `ROOMS_PER_HOUR_PER_IP` и `TRUST_PROXY` не реализованы: IP клиента не используется.
9. `leave` идемпотентен, `/log` требует членства. Открыты: подпись `pid`, политика lost,
   IP-rate-limit.
10. Caddyfile/unit/`room-deploy` устанавливаются вручную; workflow деплоит только бинарник.

## 14. Соответствие критериям жюри

| Критерий (баллы) | Чем закрываем |
|---|---|
| Путь до запуска — до 35 | Один клик на создание, ссылка с кодом, 2 клика ready, 1 клик launch |
| Надёжность — до 30 | `seq` + `Last-Event-ID` реплей, `commandId` LRU, `expectedVersion`, `-race`, журнал сбоев |
| Понятность — до 20 | Статусы цветом + текстом, бейдж ХОСТ, «следующее действие», баннер потери связи, панель журнала |
| Совместный старт — до 15 | Явные правила хоста/ready в UI и в этом документе; сценарий воспроизводим по README |
