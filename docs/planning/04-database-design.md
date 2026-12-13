# 04 — Database Design

| | |
|---|---|
| **Хранилище v0.5** | **In-memory** (Go structs) — по требованию брифа: «для MVP достаточно памяти процесса» |
| **СУБД** | Нет. `map[code]*Room` + мьютекс комнаты |
| **Персистентность** | Вне скоупа. Roadmap R2 → SQLite (DDL-набросок в §8) |
| **Связь с TRD** | JSON-контракты совпадают с [`02-trd.md`](./02-trd.md), §4 |

Документ описывает **логическую схему** так, как если бы это была БД: сущности, поля, типы,
ограничения, индексы, каскады. Это позволяет позже перенести модель в SQLite без переделки домена.

---

## 1. ER-диаграмма

```mermaid
erDiagram
  ROOM ||--o{ PARTICIPANT : "содержит"
  ROOM ||--o{ EVENT : "журнал"
  ROOM }o--|| GAME : "выбрана"
  PARTICIPANT ||--o{ COMMAND : "идемпотентность"
  GAME ||--o{ ROOM : "запускается в"

  ROOM {
    string code PK
    int64 version
    string host_pid FK
    string game_id FK "nullable"
    string launch_id "nullable"
    datetime launch_at "nullable"
    string launch_game_url "nullable"
    datetime created_at
    int64 seq
  }
  PARTICIPANT {
    string pid PK
    string room_code FK
    string name
    bool ready
    enum status "connected|lost"
    datetime joined_at
    datetime last_seen_at
  }
  EVENT {
    int64 seq PK
    string room_code FK
    string type
    string actor_pid FK "nullable"
    int64 version
    datetime ts
    json payload
  }
  GAME {
    string id PK
    string title
    string description
    json genres
    string cover_url "nullable"
    string launch_url
  }
  COMMAND {
    string command_id PK
    string participant_pid FK
    int code
    json response
    int64 seq
    datetime at
  }
```

Примечания:

- `ROOM.game_id` — `NULL` до первого выбора. `launch` обнуляется при смене игры:
  новая игра = новая сессия.
- `COMMAND` — не таблица в памяти, а LRU на 64 записи внутри `Participant`.
- `EVENT` — ring-buffer на 256 записей внутри `Room`; старые вытесняются, `seq` не переиспользуется.

---

## 2. `Room`

| Поле | Go | JSON | Тип/ограничение | Инвариант |
|---|---|---|---|---|
| `Code` | `string` | `code` | 8 симв. Crockford base32, PK | неизменяем, глобально уникален |
| `Version` | `int64` | `version` | монотонно растёт | инкремент при **любой** мутации: join, leave, game, ready, host transfer |
| `HostPID` | `string` | `hostPid` | FK → participant | всегда указывает на существующего участника |
| `GameID` | `*string` | `gameId` | `NULL` \| FK → game | `NULL` только до первого выбора |
| `Launch` | `*Launch` | `launch` | `{launchId, at, gameUrl}` \| `NULL` | сбрасывается при смене игры: новая игра = новая сессия |
| `CreatedAt` | `time.Time` | `createdAt` | UTC, RFC3339 | — |
| `Seq` | `int64` | `seq` | монотонно растёт | только для `EVENT`, не для `version` |
| `mu` | `sync.Mutex` | — | не сериализуется | вся мутация под ним |
| `byPID` | `map[string]*Participant` | — | индекс | ключи совпадают с `Participants[].PID` |
| `events` | `[]Event` | — | cap 256 | `events[len-1].Seq == Seq` |

Уникальность `code` обеспечивается `map[code]*Room` + повторная генерация при коллизии (вероятность
исчезающе мала при 40 битах, но проверка стоит 3 строки).

## 3. `Participant`

| Поле | Go | JSON | Тип/ограничение | Инвариант |
|---|---|---|---|---|
| `PID` | `string` | `pid` | 32 случ. байта, base64url | выдаётся сервером, PK внутри комнаты |
| `Name` | `string` | `name` | trim, 1..24 руны, без управляющих | не пусто |
| `AvatarURL` | `string` | `avatarUrl` | `omitempty`, HTTPS-URL | опционально; берётся из Яндекс ID при входе |
| `Ready` | `bool` | `ready` | — | `status == lost ⇒ ready == false` |
| `Status` | `Status` | `status` | `connected` \| `lost` | — |
| `JoinedAt` | `time.Time` | `joinedAt` | UTC | используется для выбора нового хоста |
| `LastSeenAt` | `time.Time` | — (не отдаём) | UTC | обновляется на каждом SSE-write/heartbeat |
| `commands` | `*lru(64)` | — | `commandId → cmdResult` | TTL нет, вытеснение по LRU |

Порядок `Participants` в снапшоте — по `JoinedAt` возрастанию (детерминированно для тестов и diff'ов).

## 4. `Event` (журнал)

| Поле | Go | JSON | Ограничение |
|---|---|---|---|
| `Seq` | `int64` | `seq` | PK, монотонный, стартует с 1 |
| `TS` | `time.Time` | `ts` | UTC, ставится сервером (не клиентом) |
| `Type` | `EventType` | `type` | см. таблицу ниже |
| `ActorPID` | `string` | `actorPid` | `omitempty`; у системных событий пусто |
| `Version` | `int64` | `version` | версия комнаты **после** мутации |
| `Payload` | `json.RawMessage` | поля верхнего уровня события | типизируется по `type` |

### Типы событий и payload

| `type` | Payload | Пишется в журнал | Broadcast |
|---|---|---|---|
| `room_created` | `{code, hostPid}` | да | — (создатель получает снапшот) |
| `participant_joined` | `{participant}` | да | да |
| `participant_left` | `{pid}` | да | да |
| `status_changed` | `{pid, status}` | да | да |
| `ready_changed` | `{pid, ready}` | да | да |
| `game_changed` | `{gameId, prevGameId}` | да | да |
| `host_changed` | `{hostPid, prevHostPid}` | да | да |
| `launched` | `{launchId, gameId, gameUrl, at}` | да | да |
| `duplicate_ignored` | `{commandId, command}` | да | **нет** (шум) |
| `command_rejected` | `{commandId, command, error}` | да | **нет** (ответ в POST) |

Правило: в журнал попадает **каждая** попытка команды, включая отклонённые и дубликаты — это
доказательство для жюри («повторная команда не создала дубль, вот запись»).

## 5. Коды доменных ошибок → HTTP

| Домен | HTTP | `code` |
|---|---|---|
| `ErrRoomNotFound` | 404 | `room_not_found` |
| `ErrNotMember` | 403 | `forbidden_not_member` |
| `ErrNotHost` | 403 | `forbidden_not_host` |
| `ErrRoomFull` | 409 | `room_full` |
| `ErrStaleVersion` | 409 | `stale_version` |
| `ErrNotAllReady` | 409 | `not_all_ready` |
| `ErrNotConnected` | 409 | `not_connected` |
| `ErrNoGame` | 409 | `no_game` |
| `ErrEmptyCommand` / `ErrInvalidName` | 400 | `bad_request` |
| HTTP-level (`limiter`, Origin) | 429/403 | `rate_limited` / `forbidden_origin` |

Маппинг — в `internal/httpapi/errors.go`; домен ничего не знает про HTTP.

---

## 6. Go-структуры (источник истины)

```go
// internal/room/room.go
type Status string

const (
    StatusConnected Status = "connected"
    StatusLost      Status = "lost"
)

type Launch struct {
    LaunchID string    `json:"launchId"`
    At       time.Time `json:"at"`
    GameURL  string    `json:"gameUrl,omitempty"`
}

type Room struct {
    Code      string        `json:"code"`
    Version   int64         `json:"version"`
    HostPID   string        `json:"hostPid"`
    GameID    *string       `json:"gameId"`
    Launch    *Launch       `json:"launch"`
    CreatedAt time.Time     `json:"createdAt"`
    Participants  []Participant `json:"participants"`
    ChatMessages  []ChatMessage `json:"chatMessages"`
    IsPersistent  bool          `json:"isPersistent"`
    MaxParticipants int         `json:"maxParticipants"`
    Seq       int64         `json:"seq"`

    mu             sync.Mutex              `json:"-"`
    byPID          map[string]*Participant `json:"-"`
    events         []Event                 `json:"-"`
    subs           map[string][]chan Event `json:"-"`
    launchVersion  int64                   `json:"-"`
    lastActivity   time.Time               `json:"-"`
    now            func() time.Time        `json:"-"`
}

type Participant struct {
    PID       string    `json:"pid"`
    Name      string    `json:"name"`
    AvatarURL string    `json:"avatarUrl,omitempty"`
    Ready     bool      `json:"ready"`
    Status    Status    `json:"status"`
    JoinedAt  time.Time `json:"joinedAt"`

    lastSeen time.Time    `json:"-"`
    commands *commandLRU  `json:"-"`
}

type Event struct {
    Seq      int64           `json:"seq"`
    TS       time.Time       `json:"ts"`
    Type     EventType       `json:"type"`
    ActorPID string          `json:"actorPid,omitempty"`
    Version  int64           `json:"version"`
    Payload  json.RawMessage `json:"payload,omitempty"`
}
```

```go
// internal/catalog/catalog.go
type Game struct {
    ID             string   `json:"id"`
    Title          string   `json:"title"`
    Description    string   `json:"description"`
    Genres         []string `json:"genres"`
    CoverURL       string   `json:"coverUrl,omitempty"`       // локальный файл после скачивания
    CoverSourceURL string   `json:"coverSourceUrl,omitempty"` // CDN-источник, только seed
    LaunchURL      string   `json:"launchUrl"`
    Embeddable     bool     `json:"embeddable"` // false: X-Frame-Options/CSP запрещают iframe
}
```

```go
// httpapi DTO
type accountDTO struct {
    DisplayName string `json:"displayName"`
    AvatarURL   string `json:"avatarUrl,omitempty"`
}
type meDTO struct {
    PID     string      `json:"pid"`
    Account *accountDTO `json:"account,omitempty"`
}
type snapshotDTO struct {
    Room  room.State      `json:"room"`
    You   meDTO           `json:"you"`
    Games []catalog.Game  `json:"games"`
    Seq   int64           `json:"seq"`
}
```

`you.account` появляется только у вошедшего через Яндекс ID; `pid` остаётся гостевой
идентичностью участника. `avatarUrl` у участника — снимок аватара на момент join; при
повторном join с другим аккаунтом обновляется.

**Правило синхронизации:** `web/src/api/types.ts` повторяет эти структуры 1:1. Любое изменение
поля — одна задача, которая правит оба файла и `04-database-design.md`.

---

## 7. Каталог игр (seed-данные)

Файл `internal/catalog/games.json`, встраивается через `//go:embed`. Ссылки проверены (HTTP 200)
на 2026-12-13. Названия, описания, жанры и обложки взяты со страниц игр на `yandex.ru/games`.

| `id` | `title` | `genres` | `coverUrl` | `launchUrl` |
|---|---|---|---|---|
| `dark-lands` | Тёмные Земли | Ролевые, Мидкорные | `/covers/dark-lands.jpg` | `https://yandex.ru/games/app/tiomnye-zemli-355610` |
| `battle-arena` | Battle Arena: РПГ онлайн | Мидкорные, Ролевые | `/covers/battle-arena.jpg` | `https://yandex.ru/games/app/battle-arena-rpg-onlain-184531` |
| `knights-princesses` | Рыцари и Принцессы | Экономические, Казуальные | `/covers/knights-princesses.jpg` | `https://yandex.ru/games/app/rytsari-i-printsessy-410637` |

Требования к seed-данным:

- `launchUrl` — публичная страница, открывается без API-ключей.
- `coverUrl` — необязателен. При отсутствии UI рисует SVG/градиент по `id` (см. `05-design-system.md`).
  Обложки **скачаны локально** в `web/public/covers/` (256×256 JPEG), чтобы не зависеть от сети;
  исходные CDN-ссылки `avatars.mds.yandex.net/get-games/.../orig` зафиксированы в истории PR.
- `description` — официальное описание игры (допускается сокращение без изменения смысла).
- Каталог не меняется в рантайме; новые игры — только правкой JSON + пересборкой.
- Дополнительно сервер умеет тянуть живую ленту тега `177` («мультиплеер»):
  `CATALOG_SOURCE=yandex` (по умолчанию), `YANDEX_CATALOG_MAX_GAMES=5`, обновление раз в час.
  При любой сетевой ошибке остаётся предыдущий snapshot. Для live-каталога `id` — это стабильный
  `appID` Яндекса, а не slug; встроенный snapshot использует человекочитаемые slug-иды.

Полный JSON-пример:

```json
[
  {
    "id": "dark-lands",
    "title": "Тёмные Земли",
    "description": "«Тёмные Земли» — захватывающая MMORPG, где вы открываете уникальных героев, собираете команду и отправляетесь в опасные фэнтезийные приключения.",
    "genres": ["Ролевые", "Мидкорные"],
    "coverUrl": "/covers/dark-lands.jpg",
    "launchUrl": "https://yandex.ru/games/app/tiomnye-zemli-355610"
  }
]
```

---

## 8. Переход на SQLite (roadmap R2) — набросок DDL

Нужен, когда появятся деплой, рестарты и история. Схема повторяет логическую 1:1.

```sql
CREATE TABLE rooms (
  code         TEXT PRIMARY KEY,
  version      INTEGER NOT NULL DEFAULT 0,
  host_pid     TEXT    NOT NULL,
  game_id      TEXT    REFERENCES games(id),
  launch_id    TEXT,
  launch_at    TEXT,
  launch_game_url TEXT,
  seq          INTEGER NOT NULL DEFAULT 0,
  created_at   TEXT    NOT NULL,
  last_seen_at TEXT    NOT NULL
);

CREATE TABLE participants (
  pid           TEXT    NOT NULL,
  room_code     TEXT    NOT NULL REFERENCES rooms(code) ON DELETE CASCADE,
  name          TEXT    NOT NULL CHECK (length(name) BETWEEN 1 AND 24),
  ready         INTEGER NOT NULL DEFAULT 0 CHECK (ready IN (0,1)),
  status        TEXT    NOT NULL CHECK (status IN ('connected','lost')),
  joined_at     TEXT    NOT NULL,
  PRIMARY KEY (room_code, pid)
);

CREATE TABLE events (
  room_code TEXT    NOT NULL REFERENCES rooms(code) ON DELETE CASCADE,
  seq       INTEGER NOT NULL,
  ts        TEXT    NOT NULL,
  type      TEXT    NOT NULL,
  actor_pid TEXT,
  version   INTEGER NOT NULL,
  payload   TEXT    NOT NULL,
  PRIMARY KEY (room_code, seq)
);

CREATE TABLE commands (
  participant_pid TEXT    NOT NULL,
  room_code       TEXT    NOT NULL,
  command_id      TEXT    NOT NULL,
  http_status     INTEGER NOT NULL,
  response        TEXT    NOT NULL,
  seq             INTEGER NOT NULL,
  at              TEXT    NOT NULL,
  PRIMARY KEY (room_code, participant_pid, command_id)
);

CREATE INDEX idx_events_room_seq ON events(room_code, seq);
CREATE INDEX idx_participants_room ON participants(room_code, status);
CREATE INDEX idx_rooms_last_seen ON rooms(last_seen_at);
CREATE UNIQUE INDEX idx_one_host ON participants(room_code) WHERE pid = rooms.host_pid; -- не поддерживается; хост валидируется в коде
```

При миграции `COMMAND` получает TTL (например, 24 ч) — в памяти достаточно LRU-64.

---

## 9. Ёмкость, GC и границы

| Параметр | Значение | Следствие |
|---|---|---|
| Комнат одновременно | 100 (цель) | ~5 МБ журналов + ~2 МБ структур |
| Участников в комнате | 8 | UI рассчитан на 2–4, остальное — список |
| Событий в комнате | 256 | Переполнение → старые вытесняются; клиент с `lastEventId` вне окна получает `reset` |
| `commandId` на участника | 64 (LRU) | Повтор в пределах сессии ловится; глубже — не гарантируем |
| Комната без активности | 6 ч | GC раз в 10 мин; непостоянные комнаты и их `room_states` удаляются, `404` |
| Рестарт процесса / деплой | — | Комнаты, чат, игра и входы восстанавливаются из SQLite (`room_states`, `sessions`). SSE переподключается, участники на время реконнекта `lost`, `ready` сброшен |

**Что НЕ храним осознанно:** IP, User-Agent, историю игр пользователя, email, токены внешних
сервисов, содержимое игры. Приватность по умолчанию: только имя и выбор игры.

---

## 10. Аккаунты Яндекс ID (persist, v0.7)

OAuth-токены Яндекса **не сохраняются**: `access_token` живёт только внутри callback-запроса,
после чего превращается в серверную сессию. Аккаунты и сессии пишутся в SQLite (`users`,
`sessions`) и переживают рестарт.

| Сущность | Поля | Инвариант |
|---|---|---|
| `Account` | `ID` (Яндекс UID), `Login`, `Name`, `AvatarURL`, `CreatedAt` | `ID` уникален; `Name` ≤ 24 рун; наружу отдаём только `Name`/`AvatarURL` |
| `Session` | `ID`, `AccountID`, `ExpiresAt` | `ID` — 32 случ. байта base64url, cookie `sid` HttpOnly |
| `PendingAuth` | `State`, `CodeVerifier`, `ReturnTo`, `ExpiresAt` | одноразовый, TTL 10 мин; `ReturnTo` — только относительный путь |

Правила:

- `pid` остаётся гостевой идентичностью участника комнаты; аккаунт — дополнительный слой.
- `Participant.AvatarURL` — снимок аватара на момент `join`; при повторном join с тем же `pid`
  обновляется вместе с `Name`.
- Сессии и pending чистятся лениво при обращении и раз в 10 минут вместе с GC комнат.
- В снапшоте `you.account` есть только `displayName` и `avatarUrl`; `login`/`yandex id`
  не покидают сервер.

---

## 11. Персистентность v0.7 (SQLite)

```sql
CREATE TABLE IF NOT EXISTS room_states (
    code TEXT PRIMARY KEY,
    state TEXT NOT NULL,              -- JSON room.State
    is_persistent INTEGER NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS catalog_snapshot (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    payload TEXT NOT NULL,            -- JSON []Game
    updated_at DATETIME NOT NULL
);

-- users: + avatar_url TEXT NOT NULL DEFAULT ''
-- sessions: + expires_at DATETIME
```

Инварианты:

- Запись комнат асинхронная (`RoomStateWriter`): `Save(State)` кладёт снапшот в map,
  фоновая горутина пишет последнее состояние пачкой через 150 мс; комната не ждёт диск.
- Перед сохранением `Snapshot()` глубоко копирует `GameTimes`, поэтому async-writer
  не разделяет map с живой комнатой.
- При старте: `LoadRoomStates` → `Manager.RestoreStates`; участники получают `StatusLost`,
  `ready=false`; комната с открытым SSE снова становится `connected`.
- `Delete`/GC удаляют строку `room_states`; просроченные непостоянные комнаты чистятся
  при старте и в GC.
- Каталог: после успешного refresh `[]Game` сохраняется; при старте показывается кэш,
  затем идёт сетевой refresh. Ошибка сети не стирает витрину.
