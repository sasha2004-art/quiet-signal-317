# 06 — План задач

| | |
|---|---|
| **Команда** | 3–4 человека, ~24 чистых часа |
| **Принцип** | атомарная задача = 15–30 минут работы агента = один PR |
| **DoD** | средний: happy path e2e, восстановление ≤ 5 с (ручной замер), `go test -race` |
| **Ветки** | `feat/Tx.y-slug`, merge только через PR (см. `07-coding-convention.md`) |

Легенда: `~мин` — оценка; зависимости указаны внутри задач, критический путь — в конце документа.

> **Статус v0.5.0 (12.12.2026, 21:15).**
>
> **Сделано:** Phase 0 (T0.1–T0.7), Phase 1 (T1.*), Phase 2 (T2.*), UI Phase 3
> (T3.1–T3.10, T3.12; a11y частично), Phase 4 (T4.1–T4.6: e2e happy/offline, host transfer,
> verify.sh, README, demo), Phase 5 (T5.1–T5.3: VPS/Caddy/HTTPS/деплой).
>
> **Осталось до защиты:** fallback-видео 3–5 мин; 3 прогона демо; e2e host disconnect,
> room_full/404; T5.5 (два устройства) и T5.6 (rollback drill); полировка 900–1100 px.
>
> **Известные долги:** `ROOMS_PER_HOUR_PER_IP`/`TRUST_PROXY` не реализованы; подпись `pid`;
> политика lost-участников; Caddy/unit/`room-deploy` ставятся вручную; fallback-видео.
>
> **Вне MVP:** 3+ UI, mobile, admin mode.
>
> **v0.6 (ветка `research/yandex-games-api`, 13.12.2026):** R-YG-1…R-YG-5 done —
> Яндекс ID OAuth (`/api/auth/*`, `/api/me`, `you.account`, `participants[].avatarUrl`),
> каталог только мультиплеерных игр Яндекс Игр (тег 177) с fallback-snapshot,
> UI-кнопка входа и фото-аватары. R-YG-6 (полный каталог с поиском) — после хакатона.
>
> **v0.7 (13.12.2026):** Phase 6 — SQLite-персистентность комнат/чата/сессий/каталога,
> парсинг сессионных тегов 177/957, hardening после аудита (deep-copy снапшота,
> grace-период хоста, stale_version, idempotent leave), e2e 6 + `verify-persistence.sh`.

---

## Phase 0 — Bootstrap & Infra

| ID | Задача | ~мин | Файлы | Verification |
|---|---|---|---|---|
| T0.1 | Инициализация репозитория: `go mod init`, `.gitignore`, README, `gh repo create --source=. --push`, protection `main` (PR + checks; approvals 0) | 20 | `go.mod`, `.gitignore`, `README.md` | `go build ./...`; `gh repo view` показывает protected branch |
| T0.2 | Makefile: `build`, `run`, `test`, `fmt`, `lint`; `.env.example` по §10.6 TRD | 20 | `Makefile`, `.env.example` | `make build` завершается успешно (пустой main) |
| T0.3 | Скелет сервера: парсинг env, `slog` JSON, `http.Server` с `ReadHeaderTimeout=5s`, `WriteTimeout=0`, graceful shutdown, `/api/healthz` со счётчиками | 30 | `cmd/server/main.go`, `internal/httpapi/router.go` | `curl -s localhost:8080/api/healthz \| jq .ok` → `true`; Ctrl+C завершает без паники |
| T0.4 | Скаффолд фронта: Vite + Vue 3 + TS strict (`noUncheckedIndexedAccess`), `tokens.css`/`base.css` из 05, dev-proxy `/api` → 8080 | 30 | `web/package.json`, `web/tsconfig.json`, `web/vite.config.ts`, `web/src/styles/*` | `pnpm --dir web build`; `pnpm --dir web dev` открывает пустую страницу без ошибок |
| T0.5 | Embed статики: копирование `web/dist` → `internal/httpapi/dist` в Makefile, `//go:embed dist`, отдача SPA на `/` | 25 | `internal/httpapi/static.go`, `Makefile` | `make build && ./bin/room` → `GET /` отдаёт `index.html`, `GET /assets/...` — файл |
| T0.6 | CI: `.github/workflows/ci.yml` (vet, `go test -race`, pnpm install/build, Playwright install + placeholder-тест) | 30 | `.github/workflows/ci.yml`, `web/e2e/smoke.spec.ts` | PR → все шаги зелёные |
| T0.7 | Каркас деплоя: `deploy/Caddyfile`, `deploy/room.service`, `deploy/remote.sh` (backup → swap → restart → healthcheck → rollback) | 30 | `deploy/*` | `shellcheck deploy/remote.sh`; `caddy validate --config deploy/Caddyfile` (в контейнере или локально) |

## Phase 1 — Domain (без HTTP)

| ID | Задача | ~мин | Файлы | Verification |
|---|---|---|---|---|
| T1.1 | Генератор кодов и PID: crypto/rand, Crockford base32 (8 симв., без I/L/O/U), повтор при коллизии | 20 | `internal/room/ids.go`, `ids_test.go` | 1000 кодов: длина 8, только разрешённый алфавит, уникальность |
| T1.2 | `Manager`: `Create`, `Get`, `Delete`, TTL-GC (6 ч), потокобезопасность | 30 | `internal/room/manager.go`, `manager_test.go` | Создание/поиск/удаление; GC удаляет просроченную комнату |
| T1.3 | `Join`/`Leave`: capacity 8, валидация имени (trim, 1–24 руны), повторный join с тем же PID не плодит участника | 30 | `room.go`, `participant.go`, `room_test.go` | 9-й join → `ErrRoomFull`; join дважды с одним PID → 1 участник; имя из пробелов → ошибка |
| T1.4 | Версия и снапшот: инкремент на мутацию, детерминированный порядок участников по `JoinedAt` | 20 | `room.go`, `snapshot.go` | После join/ready/leave версия растёт монотонно; снапшот стабилен |
| T1.5 | `ChangeGame`: только хост, `expectedVersion`, `version+1`, `ready=false` у всех | 30 | `commands.go`, `room_test.go` | Гость → `ErrNotHost`; stale → `ErrStaleVersion`; после смены все `ready=false` |
| T1.6 | `SetReady`: переключение, запрет ready при `lost`, снятие ready при переходе в `lost` | 20 | `commands.go`, `participant.go` | `ready=true` при lost → ошибка/сброс; статус lost ⇒ ready=false |
| T1.7 | `Launch`: условия (хост, ≥2, все connected+ready, game != nil), `launchId`, повторный launch идемпотентен | 30 | `commands.go`, `room_test.go` | Не все ready → `ErrNotAllReady`; повторный launch → тот же `launchId`, версия не растёт |
| T1.8 | Передача хоста при `lost`: самый ранний connected, событие `host_changed`; запрет остаться без хоста | 25 | `room.go`, `room_test.go` | Хост отвалился → новый хост = min joinedAt; вернувшийся хост остаётся участником |
| T1.9 | Журнал: `seq`, ring-buffer 256, `Replay(from)` → события или `reset`-сигнал при промахе | 30 | `events.go`, `events_test.go` | 300 событий → в буфере 256; запрос с seq=1 → reset; seq=250 → корректный хвост |
| T1.10 | Идемпотентность: LRU 64 на участника, `commandId → результат`, `duplicate_ignored` в журнал без broadcast | 30 | `commands.go`, `lru.go`, `commands_test.go` | 100 повторов одного `commandId` → 0 мутаций, 0 broadcast, 100 записей лога |
| T1.11 | Доменные ошибки + юнит-тесты на все коды из 04 §5 | 20 | `errors.go`, `errors_test.go` | Каждая ошибка распознаётся `errors.Is` |

## Phase 2 — HTTP и SSE

| ID | Задача | ~мин | Файлы | Verification |
|---|---|---|---|---|
| T2.1 | Роутер: `ServeMux` с методами, middleware (request-id, slog, recover, `MaxBytesReader` 4 КБ, timeouts) | 30 | `httpapi/router.go`, `middleware.go` | `-race` тест: паника в хендлере → 500, процесс жив |
| T2.2 | Cookie `pid` + `POST /rooms`, `POST /rooms/{code}/join`: выдача/чтение, HttpOnly/SameSite/Secure из env | 30 | `httpapi/cookie.go`, `rooms.go` | Повторный join с cookie → тот же PID; без cookie → новый + `Set-Cookie` |
| T2.3 | DTO и маппинг ошибок: `{error:{code,message,details,snapshot}}`, таблица кодов → статусы | 25 | `httpapi/dto.go`, `errors.go` | Табличный тест по всем кодам 04 §5 |
| T2.4 | `GET /api/rooms/{code}`: снапшот с `you`, `games`, `seq`; 404 | 20 | `httpapi/rooms.go` | Снапшот валиден по JSON-схеме; чужой code → 404 |
| T2.5 | SSE hub: регистрация потока, канал 64, неблокирующая отправка, drop медленного, `ping` 10 с, заголовки + flush | 40 | `httpapi/events.go`, `hub.go` | `curl -N` получает `snapshot` и `: ping`; 65 событий при зависшем клиенте → поток закрыт, комната жива |
| T2.6 | Реплей: `Last-Event-ID` (заголовок) и `?lastEventId`, `reset` при промахе, дедуп по `seq` | 30 | `httpapi/events.go` | Интеграционный тест: разрыв → reconnect → состояние идентично |
| T2.7 | Хендлеры `game`/`ready`/`launch`: `commandId`, `expectedVersion`, 403/409; launch возвращает `gameUrl` | 30 | `httpapi/commands.go` | 403 не-хост; 409 stale; повтор commandId → идентичный ответ |
| T2.8 | `leave`, `GET /log?limit=100`, `GET /catalog`; лимиты | 25 | `httpapi/rooms.go`, `catalog.go` | leave удаляет; log отдаёт seq/ts/type/actor; catalog = 3 игры |
| T2.9 | Защита: `Origin` allow-list + fixed-window rate limit на PID. IP-лимит/`TRUST_PROXY` — **backlog, не реализовано** | 30 | `httpapi/origin.go`, `ratelimit.go` | Чужой Origin → 403; 21-й запрос/с → 429 с `Retry-After` |
| T2.10 | Интеграционный сценарий через `httptest.NewServer`: 2 клиента, join, game, ready×2, launch, SSE-кадры | 40 | `httpapi/integration_test.go` | Тест зелёный под `-race`, проверяет версии и `launchId` |
| T2.11 | Наблюдаемость: счётчики в `/healthz`, сообщения `room.*`, `cmd.rejected`, `sse.drop` | 20 | `httpapi/*.go`, `cmd/server/main.go` | `/healthz` содержит rooms/streams; лог валидный JSON |

## Phase 3 — Frontend

| ID | Задача | ~мин | Файлы | Verification |
|---|---|---|---|---|
| T3.1 | `api/types.ts` (зеркало DTO) + `api/client.ts` (fetch, `ApiError`, разбор кодов) | 30 | `web/src/api/*` | `tsc --noEmit`; ошибка 409 парсится в `code` |
| T3.2 | `useRoom`: снапшот → SSE с `lastEventId`, дедуп по `seq`, reconnect, `recoveryMs` | 40 | `web/src/composables/useRoom.ts` | E2E: F5 → состояние то же; offline → баннер → online → `recoveryMs` |
| T3.3 | Home: имя, создать, вход по коду (парсинг ссылки), валидация, ошибки 404/409, подсказка про инкогнито | 30 | `screens/HomeScreen.vue` | Создание ведёт на `?room=`; вставка ссылки заполняет код; пустое имя → inline-ошибка |
| T3.4 | Room: композиция «сцена + док», header overlay (код, «Журнал», соединение), `CopyLink` | 30 | `screens/RoomScreen.vue`, `components/CopyLink.vue` | Копирование кладёт полный URL; сцена и док не перекрываются на 1440×900 |
| T3.5 | `ParticipantAvatar` в доке: кольца ready/host/connected/lost, имя, «вы», порядок по join, `+N` при переполнении | 25 | `components/ParticipantAvatar.vue` | 2 участника, lost → красное кольцо, ready у lost не отображается |
| T3.6 | `GameDeck` (колода: active + peek, wrap-around) и `GameChip` (3 чипа), только хост, cover fallback | 30 | `components/GameDeck.vue`, `GameCard.vue`, `GameChip.vue` | Гость не может кликнуть; отсутствие обложки не ломает карточку; `←`/`→` работают |
| T3.7 | CTA в доке: причины disabled, launch, состояние `launched` с «Открыть игру»; хост открывает из клика | 30 | `components/DockBar.vue`, `PrimaryAction.vue` | Кнопка объясняет, чего ждём; повторный launch не открывает 2 вкладки |
| T3.8 | `ConnectionBanner`: offline/recovered, `aria-live`, плавное появление без layout shift | 20 | `components/ConnectionBanner.vue` | Offline виден < 100 мс; recovered показывает мс |
| T3.9 | `LogPanel` как slide-over справа (не сдвигает сцену), время/тип/актор, автоскролл, `Esc` | 30 | `components/LogPanel.vue` | 100 событий не ломают скролл; `duplicate_ignored` виден; `Esc` закрывает |
| T3.10 | Empty/error состояния: 404, room_full, нет игры, сервер недоступен | 25 | `components/EmptyState.vue`, экраны | Каждое состояние имеет действие «Создать/Вернуться» |
| T3.11 | A11y и клавиатура: focus-visible, aria-busy, tab-порядок, reduced-motion | 25 | `styles/base.css`, компоненты | Весь happy path проходится с клавиатуры; фокус видим |
| T3.12 | Визуальная приёмка: контраст, кегль, состояния на проекторе/скриншоте | 20 | — | Чек-лист 05 §10 пройден |

## Phase 4 — Проверка и сдача

| ID | Задача | ~мин | Файлы | Verification |
|---|---|---|---|---|
| T4.1 | Playwright config: Chromium, 2 контекста, baseURL, retries=1, trace on failure | 25 | `web/playwright.config.ts`, `e2e/fixtures.ts` | `pnpm exec playwright test --list` видит спеки |
| T4.2 | E2E happy path: create → join → game → ready×2 → launch → оба видят `launched` | 40 | `web/e2e/room.spec.ts` | Тест зелёный локально и в CI |
| T4.3 | *(stretch)* E2E offline: `setOffline(true)` → баннер → `setOffline(false)` → состояние совпало | 30 | `web/e2e/recovery.spec.ts` | Тест стабилен 3 прогона подряд; иначе — в ручной чек-лист |
| T4.4 | Скрипт доказательств `scripts/verify.sh`: 100 дублей одного `commandId`, сравнение снапшотов двух PID, печать метрик | 30 | `scripts/verify.sh` | Вывод: `duplicates=0`, `divergence=0`, `recovery_ms=...` |
| T4.5 | Ручной чек-лист + демо-скрипт на 5 минут (включая «сбой и восстановление») | 25 | `docs/demo.md`, `README.md` | Второй человек проходит сценарий по тексту без подсказок |
| T4.6 | README: версии ОС/браузера/языков, установка, запуск, порты, env, тестовые данные, сброс состояния, ограничения | 30 | `README.md` | Чистая машина/копия репозитория запускается по README |
| T4.7 | Репетиция защиты: offline, F5, двойной клик, отвал хоста, замер `recoveryMs`, фиксация цифр | 30 | `docs/demo.md` | 3 прогона подряд без падений; цифры записаны |

## Phase 5 — Публичный стенд

| ID | Задача | ~мин | Файлы | Verification |
|---|---|---|---|---|
| T5.1 | VPS: DNS A-запись, `ufw` 22/80/443, пользователи `room`/`deploy`, sudo только на `room-deploy` | 30 | — (runbook в README) | `ssh deploy@host` без пароля; `ufw status` |
| T5.2 | Установка Caddy (статический бинарник) + systemd unit, `/etc/room/room.env` (`COOKIE_SECURE=true`, `ALLOWED_ORIGINS=https://...`) | 30 | `deploy/*` | `systemctl status caddy room`; локальный `curl 127.0.0.1:8080/api/healthz` |
| T5.3 | Первый деплой через Actions, сертификат, smoke | 30 | `.github/workflows/deploy.yml` | `curl https://room.contestprod.ru/api/healthz` → 200; замок в браузере |
| T5.4 | Проверка SSE через прокси: два браузера, событие ready < 1 с, нет буферизации | 20 | — | Событие приходит мгновенно; `curl -N https://<домен>/api/.../events` стримит |
| T5.5 | Публичный e2e: два устройства/сети, join, ready, launch, F5 | 25 | — | Сценарий проходит; `recoveryMs` записан |
| T5.6 | Учебный rollback: сломать healthcheck, убедиться, что `room.prev` вернулся | 20 | `deploy/remote.sh` | Job красный, сервис жив на предыдущей версии |

---

## Phase 6 — Персистентность, каталог, hardening (v0.7, 13.12)

| ID | Задача | Файлы | Verification |
|---|---|---|---|
| T6.1 | SQLite-персистентность комнат: `room_states`, async-writer с дебаунсом, restore при старте, lost-статусы | `internal/room/persist.go`, `internal/db/room_state.go`, `cmd/server/main.go` | `./scripts/verify-persistence.sh`; `go test -race ./internal/room ./internal/db ./internal/httpapi` |
| T6.2 | Автопарсинг сессионных игр Яндекса: теги 177/957, дедуп, фильтр по рейтингу, periodic refresh, кэш каталога в БД | `internal/catalog/yandex.go`, `internal/catalog/catalog.go`, `internal/db/catalog.go` | `go test ./internal/catalog`; `curl /api/catalog` при `CATALOG_SOURCE=yandex` |
| T6.3 | Персистентность входов: `users.avatar_url`, `sessions.expires_at`, store-адаптер в auth | `internal/auth/auth.go`, `internal/db/auth.go` | `go test ./internal/auth ./internal/db` |
| T6.4 | Hardening аудита: deep-copy `GameTimes`, grace-период lost/host, idempotent `leave`, membership `/log`, SSRF allowlist, инвайты dismiss | `internal/room/*`, `internal/httpapi/*`, `web/**` | `go test -race ./...`, `pnpm --dir web build`, e2e 6 |
| T6.5 | Доказательства и docs: `verify-persistence.sh`, README (версии/env/сброс/измерения), demo по критериям | `scripts/`, `README.md`, `docs/demo.md` | скрипты печатают `RESULT: ...=1`; жюри повторяет по demo |
| T6.6 | Модерация хоста: кик connected/lost (с `participant_left` и закрытием SSE), явная передача роли `transfer-host` | `internal/room/room.go`, `internal/httpapi/rooms.go`, `web/**` | `go test -race ./internal/room ./internal/httpapi`; e2e: кик, передача роли, освобождение lost |

---

## Распределение на 3–4 человека

| Трек | Кто | Задачи | Комментарий |
|---|---|---|---|
| A. Домен + API | бэкендер 1 | T1.*, T2.1–T2.4, T2.7–T2.10 | Ядро инвариантов, самый рискованный трек |
| B. SSE + фронт | бэкендер 2 / фуллстек | T2.5, T2.6, T2.11, T3.* | Начать с T3.1–T3.2 на моках, чтобы не ждать API |
| C. Инфра + CI/CD | DevOps-роль (совместимо) | T0.*, T5.* | CI с первого дня, деплой — во второй половине |
| D. QA + docs | любой свободный | T4.*, README, демо | Подключается после T2.4, пишет e2e и verify.sh |

Правило: **никто не ждёт**. Фронт стартует на `types.ts` + моках, домен — на юнит-тестах,
инфра — на скелете. Интеграция — после T2.4 (снапшот).

## Критический путь

```
T0.1 → T0.3 → T1.2 → T1.3 → T1.5/T1.7 → T2.2/T2.4 → T2.5 → T3.2 → T3.7 → T4.2 → T4.7
```

Всё, что не на пути (каталог, лог-панель, деплой), можно двигать и частично резать.

## Definition of Done (v0.5)

**Функционально (обязательно, локально):**

- [ ] Двое входят в комнату, выбирают игру, жмут «Готов», запускают — у обоих одна `gameUrl`.
- [ ] F5 возвращает в ту же комнату с тем же составом и игрой.
- [ ] Offline → online: состояние восстанавливается, `recoveryMs` ≤ 5 с (3 замера, худший).
- [ ] 100 повторных команд с одним `commandId` → 0 дублей и 0 мутаций (`scripts/verify.sh`).
- [ ] Двойной launch → один `launchId`, одна вкладка.
- [ ] Отвал хоста → роль переходит, ready сброшен, UI объясняет.
- [ ] Повторный join с той же cookie → тот же участник.

**Качество:**

- [ ] `go vet ./...` и `go test -race ./...` зелёные.
- [ ] E2E happy path зелёный в CI.
- [ ] CI на `main` зелёный, деплой (если включён) прошёл smoke.
- [ ] Нет ошибок в консоли браузера за сценарий.

**Артефакты:**

- [ ] README с версиями, запуском, портами, env, тестовыми данными, сбросом (`restart`), ограничениями.
- [ ] `docs/demo.md`: сценарий на 3–5 минут, включая сбой и восстановление.
- [ ] `scripts/verify.sh` с числами (дубли, расхождение, время).
- [ ] Краткое описание архитектуры (02 §2–3) и измерений (01 §7).

**Сознательно вне DoD:** persistence и recovery после рестарта, Yandex ID, 3+ участников,
чат, мобильный адаптив, HTTPS-нагрузка сверх демо.

## Что резать первым, если отстаём

1. T4.3 (offline e2e) → в ручной чек-лист.
2. T3.9 (лог-панель) → оставить JSON-эндпоинт для жюри, UI позже.
3. T5.* (публичный стенд) → локальное демо по README.
4. T3.11 (a11y-полировка) → только focus-visible и aria-live.
5. T2.8 (`leave`) → выход = закрытие вкладки, участник уходит в `lost`.

Нельзя резать: идемпотентность, версии, реплей SSE, передачу хоста, F5-восстановление —
это 30 баллов за надёжность и 15 за совместный старт.
