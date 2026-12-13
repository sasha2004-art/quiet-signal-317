# Yandex Games API: аккаунты и мультиплеерный каталог

| | |
|---|---|
| **Дата** | 2026-12-13 |
| **Ветка** | `research/yandex-games-api` |
| **Статус** | research only: production-код не менялся |
| **Артефакты** | `scripts/research/yandex_catalog_probe.go`, `docs/research/data/multiplayer-games.sample.json` |
| **Источники** | документация Яндекс Игр и Яндекс ID, публичный каталог `yandex.ru/games` (проверено 12–13.12.2026) |

---

## 0. TL;DR

1. **Игровой SDK Яндекс Игр (`YaGames.init` / `ysdk.getPlayer`) нам не подходит.**
   Он работает только внутри игры, открытой на платформе Яндекс Игр. Наш сервис — внешняя
   веб-комната, а не игра в каталоге. Через SDK нельзя получить игрока на `room.contestprod.ru`.

2. **Для аккаунтов используем Yandex ID OAuth 2.0.**
   Это тот же аккаунт, которым игрок входит в Яндекс Игры. Схема: authorization code + PKCE,
   обмен кода на токен на сервере, запрос `login.yandex.ru/info`, серверная сессия в
   `HttpOnly` cookie. Токены Яндекса в браузер не попадают.

3. **Официального публичного API каталога нет.**
   Но SPA `yandex.ru/games` сама ходит в JSON API `https://yandex.ru/games/api/...`, и он
   отдаёт теги, категории, ленту игр и детали. Запросы работают без авторизации и cookie.
   Это **недокументированный внутренний API**: может измениться или быть закрыт.

4. **Мультиплеер фильтруется тегом `177` («мультиплеер»).**
   В теге 538 игр по счётчику платформы, лента отдаёт 482 уникальные игры (5 страниц по 100).
   Явного поля `multiplayer: true` нет; есть только `tagIDs` и `categoryIDs`.
   Тег `196` («онлайн») есть у 288 из 482 игр; его используем как рейтинг/бейдж «онлайн»,
   а не как жёсткий фильтр, иначе потеряем половину мультиплеерных игр.

5. **Рекомендуемая стратегия — не тащить весь каталог в UI и не зависеть от сети на демо.**
   Серверный провайдер каталога с кэшем в памяти + встроенный snapshot на 5 проверенных
   мультиплеерных игр (текущая карусель UI держит до 5) + `CATALOG_SOURCE=static|yandex`.
   API вызывается только с сервера, не из браузера (CORS + секреты + кэш).

6. **Ночью (00:00–08:00) не меняем контракты.** Каталог можно сделать без изменения DTO
   (`catalog.Game` остаётся тем же). OAuth-вход требует как минимум `you.account` в снапшоте
   и `types.ts` — это после 08:00 и с approve Саши/Максима.

---

## 1. Два разных API: не перепутать

| API | Для чего | Где работает | Подходит нам? |
|---|---|---|---|
| **Yandex Games SDK** (`https://yandex.ru/games/sdk/v2`) | Игрок, облачные сохранения, реклама, покупки, лидерборды, асинхронный мультиплеер | Только внутри игры, открытой на Яндекс Играх (iframe платформы) | **Нет** для комнаты. Только если мы опубликуем собственную игру |
| **Yandex ID OAuth 2.0** (`https://oauth.yandex.ru`) | Вход по аккаунту Яндекса на стороннем сайте | Любой сайт с HTTPS | **Да** для аккаунтов комнаты |
| **Внутренний JSON API каталога** (`https://yandex.ru/games/api`) | Теги, категории, лента, поиск, карточка игры | Только server-side (CORS не проверяли, но браузеру он не нужен) | **Да**, с оговорками: недокументирован, кэшировать, иметь fallback |

### 1.1. Почему SDK не работает снаружи

- `YaGames.init()` загружает `/sdk.js` и общается с родительским окном платформы.
- `ysdk.getPlayer()` возвращает данные игрока только в контексте Яндекс Игр:
  уникальный ID, имя, аватар, признак авторизации.
- `ysdk.auth.openAuthDialog()` — это диалог платформы, а не OAuth-страница для стороннего сайта.
- `player.signature` (при `getPlayer({signed: true})`) позволяет игровому серверу проверить
  игрока, но требует игры на платформе и подключённых инап-покупок (секретный ключ).
- Даже локальная разработка игры идёт через страницу `yandex.ru/games/app/...?game_url=https://localhost`
  (см. «Запуск с локального сервера» в документации), то есть SDK всё равно живёт в платформе.

**Вывод:** для внешней комнаты SDK не используем. Если когда-нибудь опубликуем свою игру
«комната» в каталоге Яндекс Игр — тогда сможем использовать `getPlayer` и `signature`, но это
отдельный продукт и отдельная история.

---

## 2. Аккаунты: Yandex ID OAuth 2.0

### 2.1. Что получаем

Yandex ID — единый аккаунт Яндекса, который использует и Яндекс Игры. После OAuth-входа мы
знаем:

- `id` — постоянный уникальный идентификатор пользователя (не показываем в UI);
- `login` — логин;
- `display_name`, `first_name`, `last_name` — имя для UI;
- `default_avatar_id`, `is_avatar_empty` — аватар;
- опционально `default_email`, телефон, дата рождения — **не запрашиваем**, минимизация данных.

Этого достаточно, чтобы:
- предзаполнить имя в комнате;
- показать аватар;
- связать гостевой `pid` с аккаунтом и переживать смену устройства (в будущем);
- хранить «мои комнаты» (в будущем, с персистентностью).

### 2.2. Регистрация приложения

1. Войти на `https://oauth.yandex.ru/` под аккаунтом, к которому есть постоянный доступ.
2. Создать приложение → тип **«Для авторизации пользователей»**.
   Тип нельзя поменять после создания.
3. Заполнить название, иконку, контактную почту.
4. Платформа **«Веб-сервисы»**, указать Redirect URI:
   - прод: `https://room.contestprod.ru/api/auth/yandex/callback`
   - dev: отдельное приложение или `http://localhost:8080/api/auth/yandex/callback`
     (проверить, что Яндекс принимает `http`, иначе — HTTPS-туннель).
5. Права (scope): `login:info`, `login:avatar`. `login:email` не нужен.
6. Получить `client_id` и `client_secret`.
7. Для продакшена пройти верификацию сервиса; иначе пользователь увидит предупреждение,
   а приложение может быть в статусе «ожидает модерации» (`unauthorized_client`).

> **Риск для хакатона:** регистрация и модерация OAuth-приложения могут занять время.
> Демо не должно зависеть от этого: функция включается флагом `AUTH_ENABLED=true`, по умолчанию
> комната работает в гостевом режиме.

### 2.3. Поток

```mermaid
sequenceDiagram
  participant U as Браузер
  participant R as room (Go)
  participant O as oauth.yandex.ru
  participant L as login.yandex.ru

  U->>R: GET /api/auth/yandex?returnTo=/room/K7M2QX9P
  R->>R: state + PKCE (S256), pending-auth на 10 минут
  R->>U: 302 на oauth.yandex.ru/authorize
  U->>O: consent
  O->>R: GET /api/auth/yandex/callback?code=...&state=...
  R->>R: проверить state, достать code_verifier
  R->>O: POST /token (authorization_code)
  O->>R: access_token (+ refresh_token)
  R->>L: GET /info (Authorization: OAuth ...)
  L->>R: id, login, display_name, avatar
  R->>R: upsert account, создать сессию
  R->>U: Set-Cookie: sid (HttpOnly) + 302 returnTo
```

### 2.4. Точные запросы

**Authorize:**

```
https://oauth.yandex.ru/authorize?response_type=code
  &client_id=<client_id>
  &redirect_uri=https%3A%2F%2Froom.contestprod.ru%2Fapi%2Fauth%2Fyandex%2Fcallback
  &state=<32 случайных байта base64url>
  &scope=login%3Ainfo%20login%3Aavatar
  &code_challenge=<base64url(sha256(code_verifier))>
  &code_challenge_method=S256
```

**Token:**

```http
POST https://oauth.yandex.ru/token
Content-Type: application/x-www-form-urlencoded

grant_type=authorization_code
&code=<code>
&client_id=<client_id>
&client_secret=<client_secret>
&code_verifier=<code_verifier>
```

Ответ:

```json
{
  "token_type": "bearer",
  "access_token": "AQAAA...",
  "expires_in": 31536000,
  "refresh_token": "1:...",
  "scope": "login:info login:avatar"
}
```

**User info:**

```http
GET https://login.yandex.ru/info?format=json
Authorization: OAuth <access_token>
```

Ответ (сокращённо):

```json
{
  "id": "1000034426",
  "login": "ivan",
  "display_name": "Ivan",
  "first_name": "Иван",
  "last_name": "Иванов",
  "is_avatar_empty": false,
  "default_avatar_id": "131652443",
  "psuid": "1.AAceCw..."
}
```

Аватар: `https://avatars.yandex.net/get-yapic/<default_avatar_id>/islands-200`
(размеры: `islands-small`, `islands-50`, `islands-200` и др.).

**Refresh** (если решим хранить refresh token):

```http
POST https://oauth.yandex.ru/token
Content-Type: application/x-www-form-urlencoded

grant_type=refresh_token
&refresh_token=<refresh_token>
&client_id=<client_id>
&client_secret=<client_secret>
```

### 2.5. Серверная реализация для нашего проекта

Минимальные сущности (in-memory, как и комнаты; персистентность — R2):

```go
type Account struct {
    ID        string // внутренний, не yandex id
    YandexUID string // login.yandex.ru id
    Login     string
    Name      string
    AvatarURL string
    CreatedAt time.Time
}

type Session struct {
    ID        string
    AccountID string
    ExpiresAt time.Time
}
```

Предлагаемые HTTP-эндпоинты:

| Метод | Путь | Смысл |
|---|---|---|
| `GET` | `/api/auth/yandex` | 302 на OAuth; принимает `returnTo` (только относительный путь) |
| `GET` | `/api/auth/yandex/callback` | Обмен кода, создание сессии, 302 назад |
| `GET` | `/api/me` | `{ "authenticated": true, "account": {...} }` |
| `POST` | `/api/auth/logout` | Удалить сессию, очистить cookie |

Cookie сессии: `sid`, `HttpOnly`, `SameSite=Lax`, `Path=/`, `Secure=true` в проде,
32 случайных байта, TTL 30 дней, ротация при логине.

Конфиг:

```dotenv
AUTH_ENABLED=false
YANDEX_OAUTH_CLIENT_ID=
YANDEX_OAUTH_CLIENT_SECRET=
YANDEX_OAUTH_REDIRECT_URI=http://localhost:8080/api/auth/yandex/callback
AUTH_SESSION_TTL=720h
AUTH_PENDING_TTL=10m
```

### 2.6. Связь с комнатой

Вариант A (минимум, без изменения DTO): при логине запоминаем аккаунт на сервере; при создании
или входе в комнату, если имя пустое, подставляем `display_name`. Клиент получает имя через
существующий `you`/`participants`. Аватар пока не показываем.

Вариант B (полноценно, меняет контракт):

```json
"you": {
  "pid": "3f1c...",
  "account": {
    "displayName": "Ivan",
    "avatarUrl": "https://avatars.yandex.net/get-yapic/.../islands-200"
  }
}
```

и `participants[].avatarUrl?`. Это синхронно правится в `internal/httpapi/dto.go`,
`web/src/api/types.ts`, `docs/planning/04-database-design.md` (правило AGENTS.md §4).
После 22:00 такие изменения — только с approve Саши и Максима.

**Не меняем семантику `pid`:** он остаётся идентичностью участника внутри комнаты.
Аккаунт — дополнительный слой. Два устройства одного аккаунта в одной комнате остаются
двумя участниками, пока мы специально не решим иначе.

### 2.7. Безопасность

- `state` — одноразовый, TTL 10 минут, привязан к pending-auth; проверять на callback.
- `state` дополнительно кладётся в `HttpOnly` cookie `oauth_state` и сверяется на callback —
  это защита от login CSRF (чужой callback в браузер жертвы).
- PKCE `S256` — обязателен, даже с `client_secret`.
- `client_secret`, `access_token`, `refresh_token` — только на сервере; никогда в
  `localStorage`, в URL или в логах.
- `returnTo` — только относительный путь, начинающийся с `/`; иначе открытый редирект.
- Cookie сессии: `HttpOnly`, `Secure` в проде, `SameSite=Lax`.
- `POST /api/auth/logout` — проверка `Origin` (как у остальных мутаций).
- Rate limit на `/api/auth/*` (например, 10 запросов/мин на IP).
- Не логировать `login`, `yandex id`, токены; для отладки — внутренний `account.ID`.
- Политика конфиденциальности и согласие на обработку данных — до продакшена.

### 2.8. Что мы **не** сможем получить

- Игровой прогресс, покупки, лидерборды, уникальный ID игрока **в игре** — только через SDK
  внутри игры.
- Автоматически вступить в игровую сессию другой игры — у большинства игр нет такого API.
- Передать код комнаты в игру — только если игра сама читает `ysdk.environment.payload`
  (нужна своя игра или поддержка со стороны разработчика).
- «Друзей» и список игроков Яндекса — отдельного публичного API для этого нет.

Практический эффект для комнаты: оба игрока входят в игру под своими Яндекс ID (платформа сама
их авторизует), а комната гарантирует, что это те же люди, которых мы знаем по аккаунту.

---

## 3. Каталог игр: внутренний JSON API

### 3.1. Как нашли

SPA `https://yandex.ru/games/` отдаёт SSR-состояние `window.appState` / `window.appData`.
В `appData.apiData`:

```json
{
  "path": "/games/api",
  "urlToBackend": "https://games.yandex.ru/games/api",
  "urlToBackendSdk": "https://games-sdk.yandex.ru/games/api/sdk/v1",
  "urlToCSRF": "/csrf/actions/get"
}
```

JS-бандл каталога содержит вызовы `/catalogue/v2/...` и `/catalogue/v3/...`. Запросы идут на
`https://yandex.ru/games/api` (origin + path). Проверено `curl`: GET-запросы работают без cookie,
CSRF и авторизации; достаточно `User-Agent` и `Referer: https://yandex.ru/games/`.

### 3.2. Проверенные эндпоинты

| Что | Endpoint | Метод | Проверка |
|---|---|---|---|
| Все теги | `/catalogue/v2/tags/?lang=ru` | GET | 200, 570 тегов |
| Лента по тегу | `/catalogue/v2/feed/?lang=ru&tag_id=177&games_count=100` | GET | 200, 120 слотов на страницу |
| Следующая страница | `...&page_id=<nextPageId>` | GET | 200, курсор в `pageInfo.nextPageId` |
| Категории | `/catalogue/v2/feed/?lang=ru&with_categories=1` | GET | 200, 29 категорий |
| Лента категории | `/catalogue/v2/feed/?lang=ru&tab=for_two_persons` | GET | 200, 24 игры |
| Поиск | `/catalogue/v3/search/?query=chess&lang=ru` | GET | 200, 12 игр |
| Детали пачки | `/catalogue/v2/get_games?lang=ru` | POST | 200, body `{"appIDs":[...],"format":"app"}` |
| Детали одной | `/catalogue/v2/get_game?lang=ru` | POST | 200, body `{"appID":203195,"format":"app"}` |

Базовый URL: `https://yandex.ru/games/api`.

Пример:

```bash
curl -sS \
  -H 'User-Agent: Mozilla/5.0 ... Chrome/160' \
  -H 'Referer: https://yandex.ru/games/' \
  'https://yandex.ru/games/api/catalogue/v2/feed/?lang=ru&tag_id=177&games_count=100'
```

Ответ:

```json
{
  "feed": [
    {
      "type": "grid_layout",
      "widgets": [
        {
          "type": "game",
          "data": {
            "appID": 203069,
            "appSlug": "surf-go-ks-2-parkur-i-simuliator-keisov-203069",
            "title": "Surf GO: КС 2 Паркур и Симулятор Кейсов",
            "rating": 4.4,
            "ratingCount": 60159,
            "categoryIDs": [8, 170],
            "tagIDs": [177, 196, ...],
            "media": {
              "cover": {
                "prefix-url": "https://avatars.mds.yandex.net/get-games/...",
                "mainColor": "#081018"
              }
            },
            "features": { "age_rating": "6+", ... }
          }
        }
      ]
    }
  ],
  "pageInfo": {
    "nextPageId": "Z2FtZXNTa2lwPTEyMA==",
    "hasNextPage": true
  }
}
```

Особенности:

- `games_count=100` работает; страница может вернуть **больше** слотов (промо-блоки,
  «рекомендуем»), поэтому дубликаты обязательны к дедупликации по `appID`.
- `page_id` — непрозрачный base64-курсор (`gamesSkip=24`), не номер страницы.
  `page_id=1` даёт `400`.
- `totalPages` есть только у `/all_games`; у ленты — `pageInfo.hasNextPage`.
- `/all_games/?games_count=100&page_id=N` отдаёт весь каталог: 17 200+ игр, 172 страницы.
  Для нашей задачи это слишком много; используем тег.

### 3.3. Мультиплеер: теги и категории

Явного поля `multiplayer` нет. Есть `tagIDs` и `categoryIDs`.

| Тег | Название | Игр по счётчику | Смысл |
|---|---|---|---|
| **177** | **мультиплеер** | **538** | Основной фильтр |
| 196 | онлайн | 1152 | Сетевые игры; у 288 из 482 игр тега 177 |
| 957 | кооперативные | 56 | Кооп; 26 из 482 |
| 748 | PVP | 191 | Соревновательные; 66 из 482 |
| 129 | командные | 170 | Командные; 62 из 482 |
| 98 | для компании | 365 | Шире, чем мультиплеер; 56 из 482 |

Категории (29 штук), важные для UI:

| ID | `name` | Название | Игр |
|---|---|---|---|
| 56 | `for_two_persons` | Для двоих | 586 |
| 58 | `games_io` | Игры .io | 164 |
| 5 | `casual` | Казуальные | 7439 |
| 3 | `arcade` | Аркады | 2805 |
| 1 | `action` | Боевики | 1157 |
| 12 | `puzzles` | Головоломки | 3403 |
| 19 | `tabletop` | Настольные | 610 |
| 14 | `race` | Гоночные игры | 493 |

**Важно:** `for_two_persons` — это «игры на двоих», включая локальный хот-сит. Для комнаты,
где каждый играет со своего устройства, это **не** гарантия сетевой игры. Основной фильтр —
`tagIDs` содержит `177`. Тег `196` используем как бейдж/буст, но не как жёсткое условие:
иначе от 482 игр останется 288.

Рекомендуемая логика:

```text
include = tagIDs contains 177
score   = +2 if 196 (онлайн), +2 if 957 (кооп), +1 if 748 (PVP), +1 if 129 (команды)
badges  = online / coop / pvp / team / company
```

Финальные 20–30 игр для демо всё равно проверить руками: тег ставит платформа, а не мы.

### 3.4. Поля игры → наш `catalog.Game`

Из ленты:

```json
{
  "appID": 203069,
  "appSlug": "surf-go-...-203069",
  "title": "Surf GO: ...",
  "rating": 4.4,
  "ratingCount": 60159,
  "categoryIDs": [8, 170],
  "tagIDs": [177, 196, ...],
  "media": {
    "cover": {
      "prefix-url": "https://avatars.mds.yandex.net/get-games/.../",
      "mainColor": "#081018"
    }
  },
  "features": { "age_rating": "6+" }
}
```

Из `get_games` дополнительно: `description`, `categoriesNames`, `instruction`, `url`,
`appSlugByLang`, `features`, `counters`.

Маппинг:

```go
catalog.Game{
    ID:          strconv.Itoa(appID),                    // стабильный ID
    Title:       title,
    Description: description,                            // из get_games
    Genres:      categoriesNames,                        // или map categoryIDs -> title
    CoverURL:    coverPrefix + "/pjpg464x261",           // 464×261 JPEG
    LaunchURL:   "https://yandex.ru/games/app/" + appSlug,
}
```

- `ID` — `appID`, а не `appSlug`: slug может измениться, appID стабилен.
- `LaunchURL` — **публичная страница**, не прямой URL сборки.
- `CoverURL` — горячая ссылка на CDN Яндекса; для офлайн-демо скачать 20–30 обложек
  в `web/public/covers/` и раздавать локально (как уже требует `04-database-design.md`).
- `Description` — только для top-N игр, чтобы не делать 482 запроса `get_games`.

### 3.5. Прямой URL игры: почему не используем

`get_game` возвращает поле `url`:

```
https://app-203195.games.s3.yandex.net/203195/.../index.html
```

Это сборка игры. Технически может открыться, но:

- теряется авторизация игрока Яндекс Игр (SDK не в контексте платформы);
- не работают реклама, покупки, лидерборды, аналитика;
- страница может требовать iframe/родителя;
- это обход платформенного запуска, что противоречит правилам.

**Используем только** `https://yandex.ru/games/app/<appSlug>` (или `<appID>` — редиректит на slug).
Проверено: оба варианта отдают `200`.

### 3.6. Кэш, fallback и feature flag

```go
type Provider interface {
    Games(ctx context.Context) ([]Game, error)
}

type YandexProvider struct {
    baseURL  string
    client   *http.Client
    ttl       time.Duration
    mu        sync.Mutex
    cached    []Game
    fetchedAt time.Time
    fallback  Provider // embedded games.json
}
```

Правила:

1. Вызов только с сервера, `context` с таймаутом 10 с.
2. Один снимок при старте; при ошибке — остаётся встроенный snapshot, затем можно включить
   периодический refresh через `YANDEX_CATALOG_REFRESH` (по умолчанию `0`, то есть один раз).
3. Не более 5 страниц по 100 игр за один refresh; пауза 200–300 мс между страницами.
4. Дедупликация по `appID`; сортировка по `ratingCount`; `MaxGames` по умолчанию 5.
5. `byID` хранит все когда-либо увиденные игры: активная комната сможет дозапустить игру,
   даже если она выпала из текущей витрины после refresh.
6. Feature flag: `CATALOG_SOURCE=static|yandex`; в коде по умолчанию `yandex` (живая лента
   с fallback), а e2e/Playwright явно запускают `static` для детерминизма.
7. Snapshot для демо: 5 проверенных игр в `internal/catalog/games.json`, генерируется
   probe-скриптом (`-format catalog`); в рантайме не зависим от сети.

### 3.7. Юридические и эксплуатационные риски

- **API недокументирован.** Может измениться, потребовать cookie/CSRF, отдать 403/429.
  Поэтому fallback обязателен.
- **Условия Яндекс Игр** (п. 2.4) запрещают копирование/воспроизведение объектов сервиса вне
  его возможностей и коммерческое использование без разрешения. Для хакатонного прототипа:
  только метаданные, только ссылки на публичные страницы, без перезаливки обложек и текстов,
  без зеркала каталога. Для продакшена — официальное разрешение/партнёрский API.
- **Условия Яндекс ID API** запрещают программы для автоматизированного сбора/структурирования
  пользовательских данных и имитацию сервисов Яндекса. Мы используем OAuth только для входа,
  не парсим профили и не строим копию Яндекс Игр.
- **robots.txt** закрывает от краулеров query-параметры `/games/*?*lang=`, `pageId` и т.п.;
  наш probe — не поисковый краулер, но злоупотреблять частотой всё равно нельзя.
- **Регион/платформа.** Лента может отличаться по региону, устройству и доступности игр.
  Счётчик тега (538) и фактическая выдача (482) уже расходятся.
- **Обложки** — CDN Яндекса; для офлайна скачиваем сами, но не выдаём за свои.
- **Возрастной рейтинг** (`features.age_rating`) стоит показывать в UI; фильтр 18+ — продуктовое
  решение, не техническое.

---

## 4. Предлагаемая архитектура для проекта

```mermaid
flowchart LR
  subgraph Browser
    V["Vue 3 SPA"]
  end
  subgraph Go["room (Go, stdlib)"]
    A["httpapi /api/auth/*"]
    C["catalog.Provider"]
    S["room.Manager"]
  end
  YO["oauth.yandex.ru"]
  YI["login.yandex.ru"]
  YG["yandex.ru/games/api"]
  EXT["yandex.ru/games/app/..."]

  V -- "login" --> A
  A -- "code -> token" --> YO
  A -- "profile" --> YI
  A --> S
  V -- "snapshot + SSE" --> S
  S --> C
  C -- "fetch + cache" --> YG
  C -. "fallback: embedded JSON" .-> C
  V -. "open game" .-> EXT
```

Компоненты:

- `internal/auth` — OAuth-клиент, pending-auth, аккаунты, сессии (или `internal/account`).
- `internal/catalog` — `Provider`, `StaticProvider`, `YandexProvider`, кэш, маппинг.
- `internal/httpapi` — `/api/auth/*`, `/api/me`; снапшот получает игры из провайдера.
- `web/` — кнопка «Войти с Яндекс ID», аватар/имя, бейджи «онлайн/кооп/PVP» (после DTO).

---

## 5. План внедрения и оценки

| ID | Задача | Оценка | Меняет контракт? | Статус |
|---|---|---|---|---|
| R-YG-1 | Probe + research doc + sample | done | нет | **done** |
| R-YG-2 | `YandexSource` + кэш + fallback + тесты на фикстурах | 2–3 ч | нет | **done** |
| R-YG-3 | Snapshot 5 мультиплеерных игр + `CATALOG_SOURCE` | 1 ч | нет | **done** |
| R-YG-4 | OAuth backend (`/api/auth/*`, `/api/me`) + тесты | 3–4 ч | да (сессия/cookie) | **done** |
| R-YG-5 | UI: кнопка входа, имя/аватар, бейджи | 2–3 ч | да (`you.account`) | **done** |
| R-YG-6 | Полный каталог с поиском/категориями | 4–6 ч | возможно | после хакатона |

> Реализовано 13.12.2026 в ветке `research-yandex-games-api`:
> `internal/catalog/yandex.go` (каталог), `internal/auth` + `internal/httpapi/auth.go`
> (OAuth/PKCE/сессии), `you.account` и `participants[].avatarUrl` в DTO/types,
> кнопка «Войти с Яндекс ID» и фото-аватары в UI.
>
> Реальный OAuth-вход проверен локально: `AUTH_OK`, `displayName=Александр Князев`,
> `hasAvatar=true`, редирект на `/` и `/api/me` с сессией. Секреты — только в `.env`.

**Рекомендация до freeze 11:30:**

1. R-YG-1/R-YG-2/R-YG-3 уже сделаны: research doc, probe, каталог-провайдер и snapshot.
   Демо работает на embedded snapshot, даже если API недоступен.
2. Для живой ленты — `CATALOG_SOURCE=yandex` (в `.env.example` уже стоит). На старте сервер
   один раз тянет топ-5 мультиплеерных игр; при ошибке остаётся snapshot. Периодический
   refresh (`YANDEX_CATALOG_REFRESH=1h`) включаем только если уверены, что готовы к смене
   состава каталога у открытых комнат.
3. OAuth уже реализован и проверен реальным входом; перед мержем нужен ревью Максима
   (зона `internal/httpapi`) и синхронизация `06-tasks.md` / `AGENTS.md`.
4. 11:30 — freeze. После — только README/тег.

**Чего не делать ночью:** не менять `dto.go`, `types.ts`, `04-database-design.md`, не трогать
SSE/комнату, не деплоить (рестарт = потеря комнат).

---

## 6. Проверка probe-скрипта

```bash
# 12 самых популярных мультиплеерных игр, без сырых tagIDs
go run scripts/research/yandex_catalog_probe.go \
  -tag 177 -max-pages 10 -limit 12 -tag-ids=false \
  -out docs/research/data/multiplayer-games.sample.json

# Полный срез (482 игры) во временный файл
go run scripts/research/yandex_catalog_probe.go \
  -tag 177 -max-pages 10 -out /tmp/yg-multiplayer.json

# Только онлайн-мультиплеер + описания топ-20
go run scripts/research/yandex_catalog_probe.go \
  -tag 177 -online-only -limit 20 -details-top 20 \
  -out /tmp/yg-online.json

# Кооперативные
go run scripts/research/yandex_catalog_probe.go -tag 957 -out /tmp/yg-coop.json

# Поиск (отдельный endpoint, не покрыт probe)
curl -sS -H 'User-Agent: Mozilla/5.0' -H 'Referer: https://yandex.ru/games/' \
  'https://yandex.ru/games/api/catalogue/v3/search/?query=chess&lang=ru'
```

Скрипт использует только stdlib, имеет build tag `ignore` и не попадает в `go build ./...` /
CI. Он печатает в stderr число страниц и уникальных игр, в stdout/файл — JSON.

Проверка живого каталога в сервере:

```bash
CATALOG_SOURCE=yandex make run
curl -sS http://127.0.0.1:8080/api/healthz   # catalogSource=yandex, catalogGames=5
curl -sS http://127.0.0.1:8080/api/catalog   # те же 5 игр в snapshot
```

`CATALOG_SOURCE=static` отдаёт встроенный snapshot без сети — именно этот режим
явно запускают Playwright/e2e; в коде по умолчанию включён `yandex` с fallback на snapshot.

Фактические цифры на 12.12.2026:

- тег 177: 5 страниц по 100, 542 слота, **482 уникальные игры**;
- тег 957: 1 страница, **56 уникальных**;
- тег 748: 2 страницы, **151 уникальная** (счётчик 191);
- тег 129: 2 страницы, **170 уникальных**;
- пересечение 177 и 196: **288**; 177 и 957: **26**; 177 и 748: **66**; 177 и 129: **62**.

---

## 7. Открытые вопросы

1. Есть ли у команды Яндекс-аккаунт, готовый к регистрации OAuth-приложения и верификации?
2. Примет ли Яндекс `http://localhost:8080/...` как Redirect URI для dev?
3. Нужен ли вход в демо вообще, или достаточно гостевого `pid` + предзаполнение имени?
4. Показываем 24 проверенные игры или весь мультиплеерный каталог с поиском?
5. Готовы ли Лена/Саша к изменению DTO ради аватара и бейджей, или делаем вариант A?
6. Есть ли разрешение Яндекса на использование каталога в прототипе (для продакшена обязательно)?

---

## 8. Источники

**Яндекс Игры / SDK:**

- Подключение и использование SDK: <https://yandex.ru/dev/games/doc/ru/sdk/sdk-about>
- Данные игрока: <https://yandex.ru/dev/games/doc/ru/sdk/sdk-player>
- Переменные окружения: <https://yandex.ru/dev/games/doc/ru/sdk/sdk-environment>
- Асинхронный мультиплеер: <https://yandex.ru/dev/games/doc/ru/sdk/sdk-multiplayer-sessions>
- Запуск с локального сервера: <https://yandex.ru/dev/games/doc/ru/concepts/local-launch>
- Условия использования Яндекс Игр: <https://yandex.ru/legal/games_termsofuse/ru/>

**Яндекс ID:**

- О сервисе: <https://yandex.ru/dev/id/doc/ru/>
- Регистрация приложения: <https://yandex.ru/dev/id/doc/ru/register-client>
- Регистрация приложения для авторизации: <https://yandex.ru/dev/id/doc/ru/register-auth>
- Получение кода из URL: <https://yandex.ru/dev/id/doc/ru/codes/code-url>
- Обмен кода на токен: <https://yandex.ru/dev/id/doc/ru/codes/code-and-token>
- Информация о пользователе: <https://yandex.ru/dev/id/doc/ru/user-information>
- Обновление токена: <https://yandex.ru/dev/id/doc/ru/tokens/refresh-client>
- Юридические требования: <https://yandex.ru/dev/id/doc/ru/requirements>

**Каталог (недокументированный API, проверено вручную):**

- `https://yandex.ru/games/api/catalogue/v2/tags/?lang=ru`
- `https://yandex.ru/games/api/catalogue/v2/feed/?lang=ru&tag_id=177&games_count=100`
- `https://yandex.ru/games/api/catalogue/v2/feed/?lang=ru&with_categories=1`
- `https://yandex.ru/games/api/catalogue/v3/search/?query=chess&lang=ru`
- `POST https://yandex.ru/games/api/catalogue/v2/get_games?lang=ru`
- `https://yandex.ru/games/sitemaps/sitemap.index.xml`
- `https://yandex.ru/robots.txt`

---

## 9. Приложение: пример результата probe

`docs/research/data/multiplayer-games.sample.json` (12 игр, поля сокращены):

```json
{
  "source": "https://yandex.ru/games/api/catalogue/v2/feed/?games_count=100&lang=ru&tag_id=177",
  "fetchedAt": "2026-12-12T22:28:09+03:00",
  "tagId": 177,
  "tagTitle": "мультиплеер",
  "count": 12,
  "games": [
    {
      "id": "340749",
      "appId": 340749,
      "title": "Дыра.ио",
      "slug": "dyra-io-340749",
      "launchUrl": "https://yandex.ru/games/app/dyra-io-340749",
      "coverUrl": "https://avatars.mds.yandex.net/get-games/.../pjpg464x261",
      "coverColor": "#A0A0B0",
      "rating": 4.4,
      "ratingCount": 97772,
      "categories": [58, 5],
      "categoryNames": ["Игры .io", "Казуальные"],
      "badges": ["multiplayer", "online", "team"]
    }
  ]
}
```

Полный файл — в `docs/research/data/multiplayer-games.sample.json`.
