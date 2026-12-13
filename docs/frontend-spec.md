# Frontend Specification — Quiet Signal

> **Кому:** AI-агенту, который генерирует новый фронтенд с нуля.
> **Что менять:** только `web/**`. Бэкенд, API, SSE и БД — фиксированы.
> **Источник истины:** этот документ + `internal/httpapi/dto.go`,
> `internal/room/room.go`, `internal/catalog/catalog.go`.
> **Референс текущей реализации:** `web/src/**` (можно переписать, но контракты
> и `data-testid` сохранить).
>
> Актуальные продуктовые документы: `docs/demo.md`, `docs/audit-and-jury-plan.md`,
> `docs/planning/05-design-system.md`.

---

## 1. Продукт и главный сценарий

Веб-комната для совместного запуска игр Яндекс Игр. Один игрок создаёт комнату и
отправляет ссылку, второй входит по ней. Оба видят состав, готовность и выбранную игру;
хост запускает одну игру для всех. После F5, обрыва сети или рестарта сервера состояние
восстанавливается.

Главный сценарий (его проверяет жюри):

1. Создать комнату (имя) → скопировать ссылку.
2. Второй игрок открывает ссылку в другом профиле/инкогнито, вводит имя, входит.
3. Хост выбирает игру из каталога (гость может голосовать).
4. Оба нажимают «Готов».
5. Хост нажимает «Запустить игру».
6. У обоих открывается оверлей; игра открывается в новой вкладке (Яндекс запрещает iframe),
   таймер сессии тикает у обоих.
7. Один игрок делает F5 / offline → online / закрывает вкладку; состояние и роли
   восстанавливаются, дубликаты команд не создаются.
8. Дополнительно: рестарт сервера → комната, чат и игра восстанавливаются из SQLite.

### Критерии, под которые оптимизируется UI

| Критерий | Баллы | Что должно быть видно |
|---|---|---|
| Путь от приглашения до запуска | 35 | Ссылка, join, выбор игры, ready ×2, launch, игра у обоих |
| Надёжность | 30 | F5/offline/reconnect, идемпотентность, журнал, отсутствие дублей |
| Понятность | 20 | Участники, ready/lost, хост, «следующее действие», причины disabled |
| Совместный старт | 15 | Правила хоста и ready, один `launchId`, повторный launch не открывает вторую вкладку |

---

## 2. Жёсткие ограничения

- **Стек:** Vue 3 + Vite + TypeScript strict + Gravity UI (`@gravity-ui/uikit`).
  React-компоненты Gravity подключаются через существующие Vue-обёртки
  (`web/src/components/gravity/*`) или через `veaury`; не тащить второй UI-kit.
- **Никаких изменений бэкенда.** Все данные — из API ниже.
- **Состояние комнаты — только на сервере.** В `localStorage` разрешены только
  `lastRoomCode` и `lastName` (плюс некритичные UI-настройки).
- **Сеть:** только через `web/src/api/client.ts`. SSE — только через
  `web/src/composables/useRoom.ts` (и отдельный user-SSE в `useAuth`/App).
- **Никаких `setInterval`-опросов API.** Источник обновлений — SSE. Локальный
  `setInterval` разрешён только для отображения игрового таймера.
- **TS strict:** без `any`, без небезопасных кастов; `noUncheckedIndexedAccess`.
- **Без `v-html`.** Имена, чат, описания — только интерполяцией/текстом.
- **Один источник правды для DTO:** `web/src/api/types.ts` — зеркало
  `internal/httpapi/dto.go` и `internal/room/room.go`.
- **Идемпотентность:** каждая мутирующая команда несёт `commandId`; game/launch —
  ещё и `expectedVersion`.
- **`data-testid` сохранить** (см. §9), иначе сломаются e2e и демо-скрипты.

---

## 3. Структура проекта (рекомендуемая)

```text
web/
  index.html
  vite.config.ts          # dev-proxy /api → 127.0.0.1:8080
  tsconfig.json           # strict, noUncheckedIndexedAccess
  playwright.config.ts
  e2e/
    room.spec.ts
  src/
    main.ts
    App.vue               # boot, query ?room=, user-SSE, глобальный error toast
    api/
      types.ts            # DTO 1:1 с бэкендом
      client.ts           # fetch, ApiError, newCommandId()
    composables/
      useRoom.ts          # снапшот + SSE + команды + таймер состояния
      useAuth.ts          # /api/me, logout, глобальный currentUser
      useGameTimer.ts     # локальный счётчик + sync on pause/exit
    screens/
      HomeScreen.vue
      RoomScreen.vue
    components/
      ...                 # см. §6.4
    styles/
      tokens.css
      base.css
```

Сборка и проверки:

```bash
pnpm --dir web install --frozen-lockfile
pnpm --dir web build          # vue-tsc --noEmit && vite build
pnpm --dir web exec playwright test
```

---

## 4. API-контракт

Базовый URL — тот же origin. Cookies (`pid`, `sid`) отправляются автоматически
(`credentials: "same-origin"`).

### 4.1. Ошибки

Все ошибки — JSON:

```json
{
  "error": {
    "code": "stale_version",
    "message": "Версия комнаты устарела",
    "details": null,
    "snapshot": { "room": {}, "you": {}, "games": [], "seq": 12 }
  }
}
```

`snapshot` приходит для `stale_version` и `not_all_ready` — его нужно применить,
чтобы UI догнал состояние.

| `code` | HTTP | Смысл |
|---|---|---|
| `bad_request` | 400 | Невалидное тело/имя/игра |
| `unauthorized` | 401 | Нет `pid`/сессии |
| `forbidden_not_member` | 403 | Не участник комнаты |
| `forbidden_not_host` | 403 | Действие только для хоста |
| `forbidden_origin` | 403 | Origin не разрешён |
| `room_not_found` | 404 | Комнаты нет (в т.ч. после GC) |
| `room_full` | 409 | `MAX_PARTICIPANTS` достигнут |
| `stale_version` | 409 | `expectedVersion != room.version` + snapshot |
| `not_all_ready` | 409 | Не все connected+ready |
| `not_connected` | 409 | Участник lost |
| `no_game` | 409 | Игра не выбрана |
| `too_many_rooms` | 409 | > 3 постоянных комнат у хоста |
| `participant_connected` | 409 | Нельзя освободить место connected-участника |
| `user_busy` | 409 | Получатель инвайта уже в другой комнате |
| `rate_limited` | 429 | > лимита команд; есть `Retry-After` |
| `auth_disabled` | 404 | Яндекс ID выключен |
| `internal` | 500 | Всё остальное |

### 4.2. Типы (зеркало бэкенда)

```ts
export type ParticipantStatus = "connected" | "lost";

export interface Launch {
  launchId: string;
  at: string;          // RFC3339
  gameUrl?: string;
}

export interface Account {
  login?: string;
  displayName: string;
  avatarUrl?: string;
}

export interface Me {
  enabled: boolean;
  authenticated: boolean;
  account?: Account;
}

export interface Participant {
  pid: string;
  name: string;
  avatarUrl?: string;
  ready: boolean;
  status: ParticipantStatus;
  joinedAt: string;                 // RFC3339
  gameTime?: number;                // секунды в текущей игре
  gameTimes?: Record<string, number>; // gameId -> секунды
  inGame?: boolean;
  username?: string;                // логин Яндекс ID
  vote?: string;                    // gameId, за который голос
}

export interface Game {
  id: string;
  title: string;
  description: string;
  genres: string[];
  coverUrl?: string;
  launchUrl: string;
  embeddable: boolean; // false у Яндекс Игр: iframe запрещён
}

export interface ChatMessage {
  id: string;
  pid: string;
  senderName: string;
  text: string;
  ts: string; // RFC3339
}

export interface Room {
  code: string;
  version: number;        // для expectedVersion
  hostPid: string;
  gameId: string | null;
  launch: Launch | null;
  createdAt: string;
  participants: Participant[];
  chatMessages: ChatMessage[];
  isPersistent: boolean;
  maxParticipants: number;
  seq: number;            // последний SSE seq
}

export interface Snapshot {
  room: Room;
  you: { pid: string; account?: Account };
  games: Game[];
  seq: number;
}

export interface RoomEvent {
  seq: number;
  ts: string;
  type: EventType;
  actorPid?: string;
  version: number;
  payload?: unknown;
}

export interface SnapshotEvent extends Snapshot {
  reset: boolean;
}

export type EventType =
  | "snapshot"
  | "room_created"
  | "participant_joined"
  | "participant_left"
  | "status_changed"
  | "ready_changed"
  | "game_changed"
  | "host_changed"
  | "launched"
  | "duplicate_ignored"
  | "command_rejected"
  | "chat_message"
  | "game_time_updated"
  | "game_entered"
  | "game_exited"
  | "user_invited"
  | "catalog_updated"
  | "vote_changed";

export interface Invite {
  inviteId: string;
  roomCode: string;
  fromPid: string;
  fromName: string;
  toUsername: string;
  createdAt: string;
}

export interface MyRoom {
  code: string;
  gameId?: string;
  gameTitle?: string;
  participants: number;
  maxParticipants: number;
  isPersistent: boolean;
  updatedAt: string;
}

export interface User {
  id: string;
  username: string;
  name: string;
  createdAt: string;
  status?: "available" | "in_other_room";
}
```

### 4.3. HTTP-эндпоинты

| Метод | Путь | Тело | Успех | Основные ошибки |
|---|---|---|---|---|
| GET | `/api/me` | — | `Me` | — |
| GET | `/api/auth/yandex?returnTo=/...` | — | 302 на OAuth | 404 `auth_disabled` |
| GET | `/api/auth/yandex/callback` | — | 302 + `sid` cookie | 404 |
| POST | `/api/auth/logout` | — | 204 | 404 |
| GET | `/api/users?roomCode=CODE` | — | `{users: User[]}` | 401 без входа |
| GET | `/api/invites/pending` | — | `{invites: Invite[]}` | — |
| POST | `/api/invites/{id}/dismiss` | — | 204 | 401, 404 |
| GET | `/api/user/events` | — | SSE user_invited | 401 |
| GET | `/api/catalog` | — | `{games: Game[]}` | — |
| POST | `/api/catalog/add` | `{urlOrAppId, title?, roomCode?}` | `Game` | 400, 403, 404, 429 |
| POST | `/api/rooms` | `{name, isPersistent?}` | `Snapshot` (201) | 400, 409 `too_many_rooms`, 429 |
| GET | `/api/rooms/mine` | — | `{rooms: MyRoom[]}` | — |
| POST | `/api/rooms/{code}/join` | `{name}` | `Snapshot` | 400, 404, 409 `room_full`, 429 |
| GET | `/api/rooms/{code}` | — | `Snapshot` | 404 |
| GET | `/api/rooms/{code}/events` | `?lastEventId=N` | SSE | 401, 403, 404 |
| GET | `/api/rooms/{code}/log?limit=100` | — | `{events: RoomEvent[]}` | 401, 403, 404 |
| POST | `/api/rooms/{code}/game` | `{gameId, expectedVersion, commandId}` | `{seq, version}` | 400, 403, 404, 409 `stale_version`, 429 |
| POST | `/api/rooms/{code}/vote` | `{gameId, commandId}` | `{seq, version}` | 400, 403, 429 |
| POST | `/api/rooms/{code}/ready` | `{ready, commandId}` | `{seq, version}` | 400, 403, 409 `not_connected`, 429 |
| POST | `/api/rooms/{code}/launch` | `{expectedVersion, commandId}` | `{seq, version, launchId, gameUrl}` | 403, 409 `stale_version`/`not_all_ready`/`no_game`, 429 |
| POST | `/api/rooms/{code}/chat` | `{text}` | `{seq, version}` | 400, 403, 429 |
| POST | `/api/rooms/{code}/in-game` | `{inGame}` | `{seq, version}` | 400, 403 |
| POST | `/api/rooms/{code}/game-time` | `{addSeconds}` | `{seq, version}` | 400, 403 |
| POST | `/api/rooms/{code}/invite` | `{toUsername}` | `{seq, version}` | 400, 403, 409 `user_busy` |
| POST | `/api/rooms/{code}/kick` | `{pid}` | 204 (идемпотентно) | 403, 409 `cannot_kick_self` |
| POST | `/api/rooms/{code}/transfer-host` | `{pid}` | 204 | 403, 409 `not_connected` |
| POST | `/api/rooms/{code}/leave` | `{commandId}` | 204 (идемпотентно) | 401, 404 |

Важно: `POST /api/rooms/{code}/leave` повторно возвращает 204; `game/launch` требуют
`expectedVersion = room.version`; `chat/in-game/game-time/invite` пока без `commandId`.

### 4.4. SSE комнаты

```ts
const es = new EventSource(
  `/api/rooms/${code}/events?lastEventId=${seq}`,
  { withCredentials: true }
);
```

- `Last-Event-ID` заголовком `EventSource` задать нельзя — используйте `?lastEventId=`.
- На `open`: `connection = "connected"`, погасить баннер/показать `recoveryMs`.
- На `error`: `connection = "reconnecting"` (или `"lost"` если `!navigator.onLine`),
  не закрывать EventSource — браузер переподключится сам.
- `snapshot` приходит с `id = seq`, payload `SnapshotEvent`:
  применить целиком, `room.version` и `seq` взять из снапшота.
- Остальные события: `data = RoomEvent`. Если `ev.seq <= seq` — игнорировать (дубль).
  Иначе применить payload и установить `seq = ev.seq`, `room.version = ev.version`.
- При `online`: пересоздать EventSource с `lastEventId=seq`; замерить `recoveryMs`
  от события `online` (или обнаружения обрыва) до `open`; показывать 5 секунд.

Payload-ы событий:

| type | payload |
|---|---|
| `room_created` | `{code, hostPid}` |
| `participant_joined` | `{participant: Participant}` |
| `participant_left` | `{pid, reason?: "removed_by_host", by?}` |
| `status_changed` | `{pid, status}` |
| `ready_changed` | `{pid, ready}` |
| `game_changed` | `{gameId, prevGameId}` — сбросить ready/launch, голоса сохранить |
| `host_changed` | `{hostPid, prevHostPid}` |
| `launched` | `{launchId, gameId, gameUrl, at}` |
| `chat_message` | `ChatMessage` |
| `game_time_updated` | `{pid, gameId, gameTime, gameTimes, inGame}` |
| `game_entered` / `game_exited` | `{pid, name, inGame, gameTime}` |
| `user_invited` | `{inviteId, roomCode, fromPid, fromName, toUsername, createdAt}` |
| `catalog_updated` | `{games: Game[]}` |
| `vote_changed` | `{pid, name, gameId}` |

`duplicate_ignored` и `command_rejected` **не broadcast-ятся** в SSE — они есть только
в `GET /log` (журнал на сервере). UI-журнал показывает события, пришедшие по SSE.

### 4.5. User-SSE (инвайты)

```ts
const es = new EventSource("/api/user/events", { withCredentials: true });
es.addEventListener("user_invited", (e) => {
  const invite = JSON.parse((e as MessageEvent<string>).data);
  // { inviteId, roomCode, fromPid, fromName, toUsername }
});
```

Плюс `GET /api/invites/pending` для непрочитанных после F5. При accept/reject —
`POST /api/invites/{id}/dismiss`. Не показывать две модалки одновременно: user-SSE и
pending-список должны схлопываться по `inviteId`.

---

## 5. Состояние и поведение

### 5.1. Boot

1. `GET /api/me` → `enabled`, `account`.
2. Читать `?room=CODE` из URL.
3. Если есть `lastRoomCode === CODE` и `lastName` — автоматический `join`.
   Иначе Home с предзаполненным кодом.
4. `GET /api/rooms/mine` на Home; показать «Ваши комнаты».
5. Если авторизованы — открыть user-SSE; иначе не открывать.

### 5.2. Home

- Создать: имя 1–24 руны, чекбокс «Постоянная комната», `POST /rooms`.
- Войти: код или ссылка; нормализовать `?room=`, верхний регистр, 4–12 символов.
- Ошибки: 404 «Комнаты нет. Возможно, сервер перезапускали.», `room_full`
  «В комнате уже нет свободных мест.», 429, сеть.
- «Ваши комнаты»: код, название игры, N из max, permanent, «Вернуться» →
  `POST join` с текущим именем.
- Яндекс ID: кнопка входа, аватар/имя, выход.
- Подсказка: второй участник — инкогнито/другой профиль.

### 5.3. Room

- `you` — из снапшота; `self` — participant с `pid === you.pid`; `isHost` —
  `room.hostPid === you.pid`.
- `allReady`: `participants.length >= 2 && every(p.status === "connected" && p.ready)`.
- `canLaunch`: `isHost && !!room.gameId && allReady && !busy`.
- `launchReason` по порядку: «Ждём второго игрока» → «Выберите игру» → «Запускает хост»
  → «Ждём <имя>» → «Все готовы».
- Хост меняет игру (`POST game`), гость голосует (`POST vote`). Смена игры сбрасывает
  ready и launch, но голоса сохраняются (в т.ч. при пролистывании карточек и запуске);
  выбор игры — только хост.
- Ready: `POST ready` с commandId; при `lost` кнопка disabled; при `not_connected` —
  показать ошибку.
- Launch: guard `launching`, `canLaunch`; повторный click не должен открывать вторую
  вкладку. После `launched` — баннер, оверлей.
- Голоса: `voteCounts` из `participants[].vote`; у гостя кнопка «Голосовать»,
  после — «Мой голос»; у хоста — счётчик «N голос(ов)».
- Lost-seat и модерация: у хоста на карточке участника кнопка «⋯» → «Передать хост»
  (`POST transfer-host`) и «Кикнуть из комнаты» (`POST kick`, работает и для connected).
- Leave: `POST leave`, закрыть SSE, Home. Повторный leave сервер вернёт 204.

### 5.4. Оверлей игры

- Открывается, когда `self.inGame && room.launch && (autoGameUrl || activeGame.launchUrl)`.
- Если `activeGame.embeddable === false` — **не рендерить iframe**, показать
  fallback: «Яндекс Игры не разрешают встраивать эту игру…» + кнопка
  «Открыть игру в новой вкладке» (`window.open(launchUrl, "_blank", "noopener,noreferrer")`).
  Это штатное поведение для всех текущих игр (X-Frame-Options: SAMEORIGIN).
- Если `embeddable === true` — iframe с `allow="autoplay; fullscreen; keyboard; microphone; geolocation"`.
- Таймер: локальный `setInterval` 1 c; каждые 3 c `POST game-time` с дельтой.
  Сервер не меняет `version` от таймера.
- «Пауза» — локальный `overlayPaused`, `inGame` на сервере НЕ меняется; таймер стоит.
  «Продолжить» — снова тикает. «Выйти из игры» — `POST in-game {inGame:false}`.
- F5: `inGame` берётся из снапшота; если `true`, оверлей открывается снова.
- `game_time_updated` от другого/себя не должен закрывать оверлей; `inGame` из
  события применяется к участнику.
- При смене игры/открытии новой — `launch=null`, overlay закрывается.

### 5.5. Соединение и восстановление

- `connected` → обычный вид.
- `reconnecting` / `lost` → `ConnectionBanner` («Соединение потеряно» /
  «Переподключаемся…»), таймер останавливается, действия disabled по busy.
- После `open` → `recoveryMs` («Восстановлено за N мс»), баннер 5 c.
- Offline → `lost`; online → пересоздать SSE; при промахе журнала сервер пришлёт
  `snapshot` с `reset:true` — применить целиком.
- F5 гостя и хоста — один и тот же `pid` из cookie; сервер держит роль хоста 4 c
  (grace), поэтому F5 хоста не должен передавать роль.

### 5.6. Идемпотентность и версии

- `newCommandId()` — UUID v4 (fallback на `cmd-...`).
- Для `game`/`launch` отправлять `expectedVersion = room.version`.
- На `stale_version` с `snapshot`: применить снапшот (если `snapshot.seq >= seq`),
  один раз повторить команду с новым `room.version` и новым `commandId`.
- Не применять снапшот, который старше уже полученного `seq`; можно взять только
  `version` для ретрая.
- `duplicate_ignored` сервер обрабатывает сам; UI не должен отправлять повторный
  клик с тем же `commandId`.

---

## 6. Экраны и компоненты

### 6.1. Home (`HomeScreen.vue`)

1. Шапка: бренд «Я / Игры / Комнаты», справа вход Яндекс ID или аватар + «Выйти».
2. Hero: H1 «Во что играем?», лид 2–3 строки.
3. Две панели:
   - «Новая комната»: имя, чекбокс permanent, жёлтая CTA «Создать комнату».
   - «Подключиться к другу»: код/ссылка, CTA «Войти в комнату», подсказка.
4. «Ваши комнаты» (если есть): карточки с игрой, код, N/max, permanent, «Вернуться».
5. Ошибка (local/API/auth) — `role="alert"`.
6. Подсказка про инкогнито.

### 6.2. Room (`RoomScreen.vue`)

**Header HUD:** бренд, `ROOM #CODE` (mono), «Скопировать ссылку», hint следующего
действия, «Чат», «Журнал», аккаунт/вход.

**Сцена:** `GameDeck` — 3D-карусель карточек:
- обложка (`GameArtwork`, fallback SVG), жанр, «2+ игрока», название, описание 2 строки;
- активная карточка с бейджем «Выбрана»;
- хост: клик/стрелки/←→/колесо/свайп меняют игру;
- гость: карточки не выбирают игру, но может листать и **голосовать** за активную;
- счётчик голосов «N голос(ов)» виден всем;
- снизу «X из N» + «Игру выбирает хост» / «Голосуйте за игру — хост увидит».

**Launched banner:** «Игра запущена», название, таймер, «Пауза/Продолжить»,
«Открыть оверлей».

**Dock:**
- «Инвайт» (копировать ссылку), «Пригласить» (модалка), «Готов?/Готов».
- Карточки участников: аватар (фото или инициалы), имя, «вы», «ХОСТ», статус
  («Готов»/«В сети»/«В игре»/«Нет связи»), таймер по игре; у хоста — «⋯» с модерацией.
- Свободные слоты: `room.maxParticipants - participants.length`, кнопка «+ Свободно».
- CTA «Запустить игру»/«Открыть игру»/«В игру» + причина disabled; «Выйти».
- После `launched` — баннер, оверлей.

**Drawers/modal:**
- Чат: история, автоскролл, поле 300 символов, отправить.
- Журнал: seq, время, summary; slide-over.
- Пригласить: список `GET /users?roomCode`, фильтр себя, статус `in_other_room`;
  ручной логин; `POST invite`.
- Приглашение: модалка accept/reject; accept → dismiss + join; reject → dismiss.
- Добавить игру: URL/ID + название; `POST catalog/add`; `catalog_updated` обновит
  каталог у всех.
- Оверлей: iframe/fallback, пауза, «В новой вкладке», «Выйти из игры».

**Toasts:** «Ссылка скопирована», «Голос учтён», «Вы стали хостом», «Хост: …»,
«Место освобождено», «Игра добавлена в каталог».

### 6.3. Состояния экранов

| Состояние | UI |
|---|---|
| Загрузка | скелетоны карточек/дока, CTA loading |
| 1 участник | «Ждём второго игрока», слоты |
| ready check | CTA disabled + имя мешающего |
| launched | баннер, оверлей, таймер |
| lost | баннер связи, красный статус, ready сброшен |
| guest | карточки не выбирают игру, «Запускает хост», голосование |
| 404 | Home + «Комнаты нет…» |
| room_full | Home + «В комнате уже нет свободных мест.» |
| нет игры | CTA disabled «Выберите игру» |
| ошибка API | alert/toast, snapshot при 409 |

### 6.4. Компоненты (минимальный набор)

| Компонент | Props / события | Назначение |
|---|---|---|
| `GameDeck` | `games, activeId, canSelect, votes, myVote, canVote`; `select`, `vote` | 3D-карусель, голоса, хост-выбор |
| `GameArtwork` | `game` | coverUrl + SVG fallback |
| `PlayerCard` | `participant, roomCode, isSelf, isHost, canRemove`; `remove` | карточка участника |
| `ConnectionBanner` | `state, recoveryMs` | offline/recovered |
| `ChatPanel` | `messages, currentPid`; `send` | чат |
| `LogPanel` | `open, entries`; `close` | журнал |
| `InviteModal` | `roomCode`; `invited`, `close` | приглашение по логину |
| `InviteNotificationModal` | `fromName, roomCode`; `accept`, `reject` | входящий инвайт |
| `AddGameModal` | —; `add(url,title)`, `close` | добавить игру |
| `GameIframeModal` | `gameUrl, gameTitle, formattedTime, isPaused, embeddable`; `toggle-pause`, `close` | оверлей/fallback |
| `Gravity/*` | обёртки UI-kit | кнопки, карточки, модалки, тексты |

---

## 7. Дизайн

Светлая тема в духе Яндекс Игр; актуальные токены — `web/src/styles/tokens.css`
и `docs/planning/05-design-system.md`.

- Фон `#f4f4f6`, поверхности `#ffffff` (непрозрачные), границы `rgba(45,45,47,.08)`.
- Акцент — жёлтый `#ffd00d` только для главных CTA, выбранной игры и бейджа хоста.
- Текст `#2d2d2f`, вторичный `#6a6b70`, hint `#85868b`.
- Статусы: ready `#1fc852`, error `#ff3533`, lost — красный.
- Шрифты: YS Text / YS Display, fallback Helvetica/Arial.
- Радиусы 8/12/16/20/pill; мягкие тени, без чёрных офсетных.
- Home: карточка `min(760px, 100%)`, две панели, на узком — колонка.
- Room: карточки 320×350, соседи ±296 px, дальние ±460 px; док `min(1060px, 100%)`.
- Breakpoints: 1100, 900, 640, 400 px; мобильный адаптив — вторичный.
- Анимации: 200–460 мс, `prefers-reduced-motion` отключает.
- Не использовать полупрозрачные панели, glassmorphism, `v-html`.
- Если обложки нет/ошибка — SVG-тайл, карточка не ломается.

---

## 8. Доступность

- Все интерактивные элементы — `<button>`/`<a>`, фокус `2px #6b58ff`.
- `aria-live` на hint, доке, баннере, чате; `aria-label` на карточках/иконках.
- Статусы дублировать текстом (не только цветом).
- Диалоги — focus trap (Gravity UI), Esc закрывает; `prefers-reduced-motion`.
- Не блокировать клавиатуру; `←`/`→` листают карусель, когда фокус не в input.
- Имена/чат — только текстом, без HTML.

---

## 9. Тестируемость (обязательные `data-testid`)

| testid | Где |
|---|---|
| `name-input` | Home, поле имени |
| `create-room-btn` | Home |
| `code-input` | Home, код/ссылка |
| `join-room-btn` | Home |
| `resume-<code>` | Home, «Вернуться» |
| `room-code` | Room header |
| `game-card-<gameId>` | GameDeck |
| `vote-<gameId>` | GameDeck, кнопка голоса |
| `votes-<gameId>` | GameDeck, счётчик |
| `ready-btn` | Dock |
| `launch-btn` | Dock |
| `launched-banner` | Room |
| `participant-<pid>` | PlayerCard |
| `host-badge` | PlayerCard |
| `invite-btn`, `invite-top`, `invite-user-btn` | Dock |
| `log-btn` | Header |
| `connection-banner` | ConnectionBanner |
| `game-overlay` | GameIframeModal |
| `game-embed-fallback` | GameIframeModal, XFO fallback |
| `game-overlay-close` | GameIframeModal |

E2E (Playwright, Chromium, 2 контекста, `CATALOG_SOURCE=static`, `AUTH_ENABLED=false`,
`DB_PATH=:memory:`):

1. create → join → game → ready ×2 → launch; F5 гостя.
2. смена игры сбрасывает launch.
3. уход хоста передаёт роль.
4. offline → online восстанавливает SSE.
5. оверлей гостя живёт > 5 c, пауза не размонтирует.
6. 3 замера `recoveryMs` (баннер «Восстановлено за N мс»).
7. хост освобождает lost-место.
8. игра из каталога открывается в новой вкладке из fallback.
9. гость голосует — хост видит «1 голос».
10. 404 комнаты показывает понятную ошибку.
11. F5 хоста не передаёт роль (grace).

Команды:

```bash
pnpm --dir web build
pnpm --dir web exec playwright test
./scripts/verify.sh
./scripts/verify-persistence.sh
```

---

## 10. Definition of Done

- [ ] `pnpm --dir web build` зелёный (TS strict).
- [ ] Все 11 e2e из §9 зелёные.
- [ ] Нет ошибок в консоли за happy path.
- [ ] Состояние комнаты не хранится в localStorage (только `lastRoomCode`/`lastName`).
- [ ] Нет `any`, `v-html`, `fetch` вне `client.ts`, опросов API.
- [ ] `commandId` для game/ready/launch/vote; `expectedVersion` для game/launch;
      retry на `stale_version`.
- [ ] `embeddable:false` → fallback «Открыть в новой вкладке», без чёрного iframe.
- [ ] `maxParticipants` из снапшота, не хардкод «3».
- [ ] Все `data-testid` из §9.
- [ ] A11y: фокус, aria-live, статусы текстом, reduced motion.
- [ ] Демо по `docs/demo.md` проходится без подсказок.

---

## 11. Вне рамок

- Синхронизация состояния внутри игры и in-game session link (нужен SDK Яндекса).
- 3+ UI-тем, admin mode, мобильное приложение, чат-голос.
- Изменения бэкенда, БД, API, SSE.
- Хранение комнаты/сессии в localStorage.
- Встраивание Яндекс Игр через iframe (запрещено X-Frame-Options).

---

## 12. Промпт для агента (можно копировать целиком)

```text
Ты — senior frontend-инженер. Сгенерируй новый фронтенд в web/ по спецификации
docs/frontend-spec.md, не меняя бэкенд и API.

Стек: Vue 3 + Vite + TypeScript strict + Gravity UI. Сначала создай
api/types.ts (точно как в §4.2) и api/client.ts (fetch, ApiError, newCommandId),
затем composables/useRoom.ts (снапшот + SSE + команды + reconnect + recoveryMs),
useAuth.ts и useGameTimer.ts, затем HomeScreen.vue и RoomScreen.vue с компонентами
из §6.4. Сохрани все data-testid из §9.

Жёсткие правила:
- состояние комнаты только на сервере; localStorage — только lastRoomCode/lastName;
- сеть только через client.ts, SSE только через useRoom.ts; никаких опросов;
- commandId для мутаций, expectedVersion для game/launch, retry на stale_version;
- никакого v-html и any; имена/чат — только текстом;
- если Game.embeddable === false — не вставлять iframe, показать fallback и кнопку
  «Открыть игру в новой вкладке»;
- maxParticipants брать из room, не хардкодить;
- голосование: гость голосует, хост видит счётчик;
- lost-место: хост может освободить участника со статусом lost;
- «Мои комнаты» на Home; инвайты через /api/user/events и pending.

Проверь: pnpm --dir web build и pnpm --dir web exec playwright test (11 сценариев).
Не добавляй поля API, которых нет в спецификации. Если чего-то не хватает —
остановись и напиши вопрос, а не выдумывай контракт.
```
