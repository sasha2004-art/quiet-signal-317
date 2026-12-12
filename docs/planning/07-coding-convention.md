# 07 — Coding Conventions for AI Agents

Документ скармливается агенту в контекст перед любой задачей. Если правило противоречит коду —
прав код, но расхождение фиксируется в PR. Если противоречит этому документу — прав документ.

> **Статус v0.5.0:** backend/UI/e2e работают; актуальные файлы и дерево — ниже.
> Визуальный эталон — [`docs/design/ui-reference.md`](../design/ui-reference.md).
> Прототип до переписывания — git-тег `ui-prototype-20261212`.

**Реалии, которые нельзя забыть:**

- SSE `data` для доменных событий — **полный event** `{seq,ts,type,actorPid,version,payload}`;
  `snapshot` — отдельный формат `{room,you,games,seq,reset}`.
- Смена игры сбрасывает `launch` и `ready`.
- `ROOMS_PER_HOUR_PER_IP` и `TRUST_PROXY` — reserved, не реализованы.
- `/log` не проверяет членство; `leave` не использует `commandId`.
- E2E запускается через `webServer` (`make build` + `bin/room`), 4 теста.

---

## 1. Дерево репозитория

```
.
├── .github/
│   ├── pull_request_template.md
│   └── workflows/
│       ├── ci.yml              # PR + main: backend (vet/race/build), frontend (build + e2e)
│       └── deploy.yml          # main: build → rsync → room-deploy → smoke
├── cmd/server/main.go          # env, сборка, GC, graceful shutdown
├── internal/
│   ├── room/                   # домен, без HTTP
│   │   ├── room.go             # Room, Participant, State, Join/Leave, host transfer
│   │   ├── events.go           # Event, ring-buffer 256, replay
│   │   ├── streams.go          # Subscribe/Attach/Detach, SSE-каналы
│   │   ├── commands.go         # ChangeGame/SetReady/LaunchGame, LRU идемпотентности
│   │   ├── manager.go          # map[code]*Room, TTL/GC, Stats
│   │   ├── ids.go              # code/PID/launchID, sanitize name
│   │   ├── errors.go
│   │   └── room_test.go
│   ├── httpapi/
│   │   ├── router.go
│   │   ├── api.go              # Config, API, writeJSON/decode
│   │   ├── rooms.go            # create/join/get/log/leave/catalog
│   │   ├── commands.go         # game/ready/launch
│   │   ├── sse.go              # event-stream, replay, heartbeat
│   │   ├── dto.go
│   │   ├── errors.go
│   │   ├── cookie.go
│   │   ├── ratelimit.go
│   │   ├── origin.go
│   │   ├── static.go           # //go:embed dist + maintenance fallback
│   │   ├── health.go
│   │   ├── dist/               # копия web/dist (gitignore, .gitkeep)
│   │   └── *_test.go
│   └── catalog/
│       ├── catalog.go
│       ├── games.json          # 3 реальные игры Яндекс Игр
│       └── catalog_test.go
├── web/
│   ├── src/
│   │   ├── main.ts
│   │   ├── App.vue             # Home/Room, autoJoin по URL+localStorage
│   │   ├── api/
│   │   │   ├── client.ts       # единственное место fetch
│   │   │   └── types.ts        # зеркало Go DTO
│   │   ├── composables/useRoom.ts # snapshot + EventSource + reducer + actions
│   │   ├── components/         # GameDeck, GameCard-арт, PlayerCard, LogPanel, …
│   │   ├── screens/
│   │   │   ├── HomeScreen.vue
│   │   │   └── RoomScreen.vue
│   │   ├── utils/              # avatar, game themes
│   │   └── styles/             # tokens.css, base.css
│   ├── e2e/room.spec.ts        # 4 Playwright-теста
│   ├── playwright.config.ts
│   ├── index.html
│   ├── package.json
│   ├── .npmrc                  # registry.npmjs.org
│   ├── pnpm-lock.yaml
│   ├── tsconfig.json
│   └── vite.config.ts
├── deploy/
│   ├── Caddyfile               # HTTPS, HTTP/2, flush_interval -1
│   ├── room.service            # systemd, user room, ProtectSystem
│   └── remote.sh               # /usr/local/bin/room-deploy: swap + healthcheck + rollback
├── scripts/verify.sh           # 100 дублей, snapshots, повторный launch
├── docs/
│   ├── planning/               # 01–08
│   ├── design/                 # UI reference + скриншоты
│   ├── demo.md
│   └── task.txt
├── .env.example
├── AGENTS.md
├── Makefile                    # build/run/test/e2e
├── README.md
└── go.mod
```

Правила размещения: новый домен — новый файл в `internal/room`; новый экран — `screens/`;
переиспользуемый UI — `components/`; новая команда — метод `room` + POST-хендлер, не наоборот.

## 2. Git и командная работа (GitHub, `gh`)

| Правило | Детали |
|---|---|
| Ветка `main` защищена | PR обязателен, прямой push запрещён, CI должен быть зелёным; approvals сейчас 0 |
| Ветки | `feat/<task-id>-<slug>`, `fix/<task-id>-<slug>`, `chore/<slug>` |
| Коммиты | Conventional Commits: `feat(room): reset ready on game change` |
| PR | Один PR = одна задача из `06-tasks.md`; diff ≤ ~300 строк; описание по шаблону |
| Merge | Squash + delete branch. История `main` линейная |
| Теги | `v0.5.0` текущий; `demo-YYYYMMDD` перед защитой |
| Freeze | За 60 минут до защиты `main` замораживается, деплой запрещён |

Типовой цикл:

```bash
gh repo create <org>/quiet-signal-317 --private --source=. --push
git switch -c feat/T1.3-ready-reset
# ... код + тесты ...
make test
gh pr create --fill --base main
gh pr checks --watch
gh pr merge --squash --delete-branch
```

Правила ревью: смотреть (1) инварианты домена, (2) тесты на новое поведение, (3) отсутствие секретов,
(4) синхронность `types.ts` ↔ Go DTO. Стилистические придирки — только если мешают читать.

Опасные операции (`gh pr merge --admin`, force-push в `main`, удаление ветки с незамерженным кодом)
запрещены без явного согласия команды.

## 3. Go

### Общее

- `gofmt` обязателен; `go vet ./...` — часть DoD.
- Только stdlib. Новая зависимость — отдельный PR с обоснованием «что она заменяет ≥ 100 строк».
- Экспортируется минимум: имя пакета не повторяется в типе (`room.Room`, а не `room.RoomModel`).
- `panic` только в `main` при невозможности старта. В хендлерах и домене — `error`.
- Время — `time.Now().UTC()`; для тестов часы инжектируются (`now func() time.Time`).
- ID — `crypto/rand` + base32 Crockford; `math/rand` для идентификаторов запрещён.

### Ошибки

```go
// internal/room/errors.go
var (
    ErrRoomNotFound = errors.New("room not found")
    ErrNotMember    = errors.New("not a member")
    ErrNotHost      = errors.New("not a host")
    ErrRoomFull     = errors.New("room is full")
    ErrStaleVersion = errors.New("stale version")
    ErrNotAllReady  = errors.New("not all participants are ready")
)
```

- Оборачивать с контекстом: `fmt.Errorf("join room %s: %w", code, ErrRoomFull)`.
- HTTP-слой маппит через `errors.Is` в `httpapi/errors.go`. Домен про HTTP не знает.
- Тексты ошибок — английский, нижний регистр, без точки. Пользовательские тексты — только на фронте.
- `200` с `{"error": ...}` запрещён: только соответствующий HTTP-статус.

### Мьютексы и конкурентность

- Один `sync.Mutex` на комнату: `// mu guards Version, HostPID, GameID, Launch, Participants, seq, events`.
- **Никакого I/O под мьютексом.** Под локом — только мутация и `select { case ch <- frame: default: }`.
- Чтение для снапшота — тоже под локом (копия), наружу отдаётся значение, а не указатели на поля.
- HTTP-хендлер не хранит указатель на `Participant` дольше одного вызова.
- Любой цикл с горутинами обязан иметь путь завершения по `ctx.Done()`.

### HTTP

- Хендлер ≤ 40 строк: декод → валидация → вызов домена → ответ/ошибка.
- `http.MaxBytesReader` на тело, `DisallowUnknownFields`.
- Никаких `map[string]any` в ответах — только типизированные DTO.
- `context.Context` — первый аргумент; таймауты на внешние вызовы (у нас их нет).
- SSE: `WriteTimeout` сервера = `0`, `SetWriteDeadline` на каждый кадр, `Flush` после кадра.
- Cookie: `HttpOnly`, `SameSite=Lax`, `Secure` из env; значение — только `crypto/rand`.

### Тесты

- Табличные, с `t.Run`, изоляция через `t.Parallel()` где безопасно.
- Обязательный минимум на задачу: happy path + один негативный + идемпотентность/версия, если менялись.
- `go test -race ./...` — локально и в CI.
- В интеграционных тестах использовать `httptest.NewServer`, а не мокать `http.ResponseWriter`.

## 4. TypeScript / Vue

- `strict: true`, `noUncheckedIndexedAccess: true`, `noImplicitAny`. `any` запрещён, `unknown` — можно.
- Один компонент — один файл, имя `PascalCase.vue`, `<script setup lang="ts">` первым блоком.
- Сетевые вызовы — **только** в `api/client.ts`; SSE — только в `composables/useRoom.ts`.
- Состояние комнаты — только в `useRoom.ts`. Компоненты получают `props`, эмитят `emit`, не мутируют
  общий объект напрямую.
- Никакого `v-html`. Только интерполяции (XSS).
- Стили: `scoped` + CSS-переменные из `tokens.css`. Inline-стили допустимы только для вычисляемой
  геометрии (например, `--i`), не для цвета/размеров.
- Ошибки API — типизированный `ApiError { code, message }`; UI маппит `code` → микрокопирайт из 05.
- `localStorage` — только для `lastRoomCode` и `lastName` (удобство), **не для состояния комнаты**.
- Никаких `setInterval`-опросов: источник обновлений — SSE.
- Все `EventSource` закрываются в `onBeforeUnmount`.

### Синхронизация контракта

`web/src/api/types.ts` — ручное зеркало Go DTO. Изменение любого поля — **одна задача**, которая:

1. правит Go-структуру;
2. правит `types.ts`;
3. правит `docs/planning/04-database-design.md`;
4. добавляет/обновляет тест на сериализацию.

PR, который меняет только одну сторону, отклоняется на ревью.

## 5. CI/CD и деплой

- Workflows — тоже код: изменения только через PR, без прямых правок в `main`.
- Секреты — только в GitHub Secrets; в репозитории нет ни ключей, ни `.env` с прод-значениями.
- Деплой запускается **только** merge в `main` (или `workflow_dispatch`), не с ноутбука.
  Ручной деплой допустим лишь при первичной настройке VPS.
- `deploy/remote.sh` обязан иметь rollback: healthcheck не прошёл → вернуть `room.prev`.
- Не логировать секреты и cookie; `set -x` в деплой-скриптах запрещён.
- После деплоя обязателен smoke: `/api/healthz` 200 и одно SSE-событие.
- Помнить: деплой = рестарт = потеря комнат. Во время демо — не деплоить.

## 6. Протокол работы AI-агента

1. Прочитай `01-prd.md` → `02-trd.md` → свою задачу в `06-tasks.md`. Не начинай с кода.
2. Найди точку изменения; если она вне «Затрагиваемых файлов» задачи — обоснуй в PR.
3. Сделай минимальный diff. Рефакторинг «заодно» — отдельная задача.
4. Добавь тесты, указанные в `Verification`.
5. Прогони `make test` (или минимум `go vet ./... && go test -race ./...` + `pnpm --dir web build`).
6. Обнови документацию, если изменился контракт/инвариант.
7. Создай PR через `gh`, приложи вывод проверки. Не мержи без approve.
8. Застрял > 20 минут — оставь заметку в PR и переключись на другую задачу.

Запрещено:

- менять `main` напрямую, пушить секреты, отключать тесты/линт, чтобы «стало зелёным»;
- хранить состояние комнаты на клиенте или в URL;
- добавлять сторонние Go-зависимости без согласования;
- обходить мьютекс комнаты «на время»;
- глотать ошибки (`_ = err`, пустой `catch`);
- оставлять `TODO` без задачи в `06-tasks.md`.

## 7. Definition of Done задачи

- [ ] Код компилируется: `go build ./...`, `pnpm --dir web build`.
- [ ] `go vet ./...` и `go test -race ./...` зелёные.
- [ ] Тест из `06-tasks.md` (колонка Verification) проходит.
- [ ] Нет новых `any`, `panic`, `fmt.Println`, `TODO` без тикета.
- [ ] Контракт синхронизирован (`types.ts` ↔ Go DTO), если менялся.
- [ ] PR ≤ ~300 строк, описание заполнено, CI зелёный (approvals сейчас 0).
