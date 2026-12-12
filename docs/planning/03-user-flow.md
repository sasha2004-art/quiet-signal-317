# 03 — User Flow

| | |
|---|---|
| **Акторы** | Хост (создатель), Гость, Сервер (источник истины), Страница игры Яндекс Игр |
| **Ограничение** | 2 участника в демо, десктопный Chrome; локальный сервер и публичный стенд на VPS |
| **DoD** | сценарий воспроизводится по README за 3–5 минут, включая сбой и восстановление |

> **Статус v0.5:** основные сценарии и негативные N1–N7 покрыты unit/e2e; публичный стенд —
> `https://room.contestprod.ru`. Демо-скрипт — [`docs/demo.md`](../demo.md).

---

## 1. Экраны и маршруты

Роутера нет: экран выводится из URL и состояния.

| URL | Экран | Состояния |
|---|---|---|
| `/` | **Home** | `idle` (создать/войти), `loading`, `error` (комната не найдена / полная), `joined` |
| `/?room=K7M2QX9P` | **Room** | `loading`, `waiting` (один участник), `ready_check`, `launched`, `lost`, `error` |
| — | **Log panel** | выдвижная панель внутри Room: `empty`, `filled`, `error` |

Переходы: `Home → Room` (после create/join), `Room → Home` (leave), внешняя вкладка игры
(`Room → new tab → Room`, состояние не теряется).

---

## 2. Основной сценарий: создание и вход

```mermaid
sequenceDiagram
  autonumber
  actor H as Хост — браузер A
  participant API as Go API
  participant R as Room
  actor G as Гость — браузер B (инкогнито)

  H->>API: POST /api/rooms {"name":"Аня"}
  API->>R: Create(name) → code, pid
  API-->>H: 201 snapshot + Set-Cookie pid
  Note over H: Экран Room. Код K7M2QX9P, кнопка «Скопировать ссылку»

  H->>G: Ссылка (мессенджер, устно, QR — как угодно)
  G->>API: GET /?room=K7M2QX9P
  API-->>G: SPA (статика)
  G->>API: GET /api/rooms/K7M2QX9P
  API-->>G: 200 snapshot (без cookie — только просмотр)
  Note over G: Экран входа: «Введите имя и войдите»
  G->>API: POST /api/rooms/K7M2QX9P/join {"name":"Боря"}
  API->>R: Join(new pid) — проверка capacity
  R-->>API: версия+1, событие participant_joined
  API-->>G: 200 snapshot + Set-Cookie pid
  API--)H: SSE participant_joined
  API--)G: SSE snapshot
```

**Ожидание:** у хоста появляется второй участник в течение 100 мс после join; статус «подключён».

---

## 3. Основной сценарий: выбор игры → готовность → запуск

```mermaid
sequenceDiagram
  autonumber
  actor H as Хост
  participant API as Go API
  participant R as Room
  actor G as Гость

  H->>API: POST /game {"gameId":"dark-lands","expectedVersion":3,"commandId":"c1"}
  API->>R: ChangeGame(host, version, c1)
  R-->>API: version=4, ready=false у всех, game_changed
  API-->>H: 200 {"version":4,"seq":11}
  API--)H: SSE game_changed
  API--)G: SSE game_changed
  Note over G: Карточка игры обновилась, ready сброшен

  H->>API: POST /ready {"ready":true,"commandId":"c2"}
  G->>API: POST /ready {"ready":true,"commandId":"c3"}
  API--)H: SSE ready_changed
  API--)G: SSE ready_changed
  Note over H,G: «Все готовы» → кнопка «Запустить» активна

  H->>API: POST /launch {"expectedVersion":4,"commandId":"c4"}
  API->>R: Launch(host, version, все ready?)
  API-->>H: 200 {"launchId":"l-1","gameUrl":"https://yandex.ru/games/app/...","seq":14}
  Note over H: window.open в обработчике клика — popup разрешён
  API--)G: SSE launched
  Note over G: Экран: «Игра запущена» + крупная кнопка «Открыть игру»
```

**Ожидание:** у обоих одна и та же `gameUrl`; у гостя вкладка не открывается сама (popup blocker),
он видит CTA. Смена игры после запуска сбрасывает `launch` и ready — начинается новый цикл.

---

## 4. Жизненный цикл комнаты

```mermaid
stateDiagram-v2
  [*] --> WaitingForPlayers: POST /rooms
  WaitingForPlayers --> WaitingForPlayers: join / leave
  WaitingForPlayers --> SelectingGame: участников ≥ 2
  SelectingGame --> SelectingGame: смена игры хостом (version+1, ready=0)
  SelectingGame --> ReadyCheck: хотя бы один ready
  ReadyCheck --> SelectingGame: смена игры (ready сброшен)
  ReadyCheck --> ReadyCheck: ready / unready / lost / reconnect
  ReadyCheck --> Launched: launch (все connected и ready)
  Launched --> SelectingGame: смена игры (новый цикл)
  WaitingForPlayers --> [*]: TTL 6ч / все ушли
  SelectingGame --> [*]: TTL 6ч
  ReadyCheck --> [*]: TTL 6ч
  Launched --> [*]: TTL 6ч
```

Состояние комнаты **не хранится отдельным полем** — оно выводится из данных:
`participants`, `ready`, `game`, `launch`, `version`. Диаграмма описывает поведение, а не enum в коде.

## 5. Статусы участника

```mermaid
stateDiagram-v2
  [*] --> connected: join
  connected --> ready: POST /ready true
  ready --> connected: POST /ready false
  connected --> lost: SSE поток закрыт / offline
  ready --> lost: SSE поток закрыт (ready снимается)
  lost --> connected: reconnect (SSE open)
  connected --> [*]: leave
  ready --> [*]: leave
  lost --> [*]: leave / TTL
```

Правила:

- `lost` **всегда** имеет `ready=false`; вернувшийся участник подтверждает готовность заново.
- `lost` не удаляет участника: место и имя сохраняются, чтобы после F5 человек вернулся собой.
- Хост, ушедший в `lost`, отдаёт роль самому раннему `connected`.

---

## 6. Негативные сценарии

| # | Триггер | Поведение сервера | Что видит пользователь |
|---|---|---|---|
| N1 | **F5 в комнате** | Cookie `pid` жив → участник тот же, дубликата нет; снапшот отдаёт `seq=N` | Скелетон < 300 мс, затем то же состояние; тост «Вы вернулись в комнату» |
| N2 | **Обрыв сети** | Поток закрывается по deadline; статус `lost`; `ready` снят; при возврате — `Last-Event-ID` догон | Баннер «Соединение потеряно. Переподключаемся…», статус красный; при восстановлении — «Восстановлено за N мс» |
| N3 | **Двойной клик «Готов»** | Второй POST с тем же `commandId` → сохранённый ответ, мутации нет | Кнопка не мигает, состояние стабильно |
| N4 | **Двойной клик «Запустить»** | Второй вызов возвращает существующий `launchId` | Одна вкладка игры, не две |
| N5 | **Одновременная смена игры** (два таба хоста) | Проигравший получает `409 stale_version` + снапшот | Тост «Состояние обновилось», карточка перерисовывается |
| N6 | **Смена игры при ready/launch** | `version+1`, все `ready=false`, `launch=nil`, broadcast | Все статусы гаснут, баннер запуска исчезает, подпись «Игра изменилась — подтвердите готовность» |
| N7 | **Отвал хоста** | `host_changed` → самый ранний `connected` | У нового хоста появляется бейдж **ХОСТ** и доступ к выбору игры |
| N8 | **Третий участник** (если `MAX=2`) | `409 room_full` | Экран «Комната заполнена» + кнопка «Создать свою» |
| N9 | **Неверный код** | `404 room_not_found` | Empty state: «Комнаты нет — возможно, сервер перезапускали» + поле кода |
| N10 | **Рестарт сервера** | Комнат нет, все запросы `404` | Баннер «Комната недоступна» + «Создать новую» (ограничение указано в README) |
| N11 | **Popup заблокирован у гостя** | Ничего (сервер не управляет вкладками) | Кнопка «Открыть игру» — пользователь жмёт сам |
| N12 | **Флуд / залипшая кнопка** | Token bucket → `429` + `Retry-After` | Тост «Слишком часто», кнопка на паузе 1 с |
| N13 | **Launch при неготовом** | `409 not_all_ready` + список мешающих | Подсветка того, кто не готов; кнопка объясняет причину |
| N14 | **Пустое/длинное имя** | `400 bad_request` (trim, ≤ 24 рун) | Inline-ошибка под полем |
| N15 | **Одна и та же игра дважды** | `version+1` всё равно (сброс ready) — трактуем как явное подтверждение | «Игра та же, готовность сброшена» |

---

## 7. Таймлайн восстановления (N2), который показываем жюри

```
t=0.0 с   Жюри выключает сеть в DevTools (Offline)
t≈0.05 с  EventSource error → UI: баннер «Соединение потеряно», статус lost
t≈0.1 с   Сервер: write error / закрытие потока → participant status=lost, ready=false
t=...     Сеть включается
t≈0.8 с   EventSource retry → GET /events?lastEventId=N
t≈0.9 с   Сервер проигрывает пропущенные события → состояние совпадает
t≈1.0 с   UI: баннер исчезает, «Восстановлено за ~900 мс»
```

Целевой p95 — **≤ 5 с** (DoD средний), ожидаемое фактическое — **< 1.5 с** локально.
Метрика выводится в панель журнала и в консоль, чтобы её можно было назвать вслух на защите.

---

## 8. Проверочный сценарий для жюри (5 шагов)

1. Открыть `http://127.0.0.1:8080` (или `https://room.contestprod.ru` на VPS) в обычном окне →
   «Создать комнату» → имя «Аня».
2. Скопировать ссылку, открыть в **инкогнито** → имя «Боря» → войти.
3. Хост выбирает игру → оба жмут «Готов» → хост жмёт «Запустить» → у обоих одна игра.
4. Гость обновляет страницу (F5) → возвращается в ту же комнату, тот же состав.
5. Гость в DevTools → Offline на 5 с → Online → статус и состав совпадают, в журнале
   видно `status_changed`, `snapshot`, `recoveryMs`.

Публичный вариант: `https://room.contestprod.ru/?room=...` открывается и с другого устройства
(телефон/ноутбук); cookie `Secure`, поэтому только HTTPS. Если сеть в аудитории недоступна —
переключаемся на локальный стенд без изменения сценария.

Дополнительно (по запросу жюри): двойной клик по «Запустить» → одна вкладка; отвал хоста →
роль переходит гостю.
