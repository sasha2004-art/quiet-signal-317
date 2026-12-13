# AGENTS.md — правила для AI-агентов

Проект: веб-комната для совместного запуска игр Яндекс Игр (трек 1).
**Стоп кодинг: 13.12.2026, 11:30 MSK.** Демо — 12:00. Времени на «потом поправим» нет.

Этот файл — краткая операционная инструкция. Детали — в `docs/planning/`.

---

## 0. Перед первой строкой кода

1. Прочитай `docs/planning/02-trd.md` §4–§7 (API, SSE, конкурентность).
2. Прочитай `docs/planning/04-database-design.md` (DTO, события, инварианты).
3. Найди свою задачу в `docs/planning/06-tasks.md` — работай только по ней.
4. Сверься с `docs/planning/07-coding-convention.md` (детальные правила кода).
5. Посмотри `docs/planning/08-roadmap.md` — кто в каком блоке и что нельзя ломать.
6. UI собран в `web/` (Vue 3 + Vite); визуальный эталон и карта фейков — `docs/design/ui-reference.md`.
   Если переписываешь фронтенд с нуля — спецификация: `docs/frontend-spec.md`.
7. Демо и проверки: `docs/demo.md`, `scripts/verify.sh`, `make e2e`.
8. Деплой/восстановление VPS: `deploy/README.md`.

Если задачи нет в `06-tasks.md` — **не начинай**: сначала заведи её (issue + PR в план).

## 1. Роли и зоны владения

| Зона | Владелец | Правило |
|---|---|---|
| `internal/room/*` кроме `events.go`, `streams.go` | Максим | не править без его approve |
| `internal/room/events.go`, `streams.go` | Саша | контракт SSE-шины |
| `internal/httpapi/*` кроме `dto.go`, `errors.go`, `sse.go` | Максим | — |
| `internal/httpapi/dto.go`, `errors.go`, `sse.go` | Саша | изменения только вместе с `web/src/api/types.ts` |
| `internal/catalog/*` | Максим | — |
| `web/**` | Лена | визуальный эталон — `docs/design/ui-reference.md`; Саша — ревью |
| `.github/**`, `deploy/**`, `README.md`, `AGENTS.md` | Саша | — |
| `docs/planning/06`, `08` | Саша | — |

Саша **не работает ночью** (00:00–08:00). Ночью контракты API не меняются.

## 2. Git-модель

### Ветки

```
main                      # protected: PR + зелёные checks, force-push запрещён
feat/T2.5-sse-hub         # новая фича, ID задачи обязателен
fix/T3.7-double-launch    # багфикс
chore/T0.6-ci             # инфраструктура
```

- Одна задача = одна ветка = один PR. Diff ≤ ~300 строк.
- Ветка живёт ≤ 4 часов. Не «дорабатывай потом» — мерж или закрывай.
- Перед PR обязательно: `git fetch origin && git rebase origin/main`.

### Коммиты (Conventional Commits)

```
feat(room): reset ready on game change
fix(sse): replay events after Last-Event-ID
test(httpapi): cover duplicate commandId
chore(ci): cache pnpm store
docs(planning): add 18h roadmap
```

Формат: `type(scope): imperative summary`. Без «update», «fixes», «wip».

### Полный цикл

```bash
git switch main && git pull
git switch -c feat/T1.5-change-game

# ... код + тесты ...

go vet ./... && go test -race ./...
pnpm --dir web build

git add <files>                 # НЕ git add -A, если есть сомнения
git commit -m "feat(room): change game resets ready"
git fetch origin && git rebase origin/main
git push -u origin HEAD

gh pr create --fill --base main
gh pr checks --watch
gh pr merge --squash --delete-branch
```

### Запрещено

- `git push origin main`, `git push --force` в `main`, `gh pr merge --admin`.
- Коммитить `.env`, ключи, токены, `bin/`, `node_modules/`, `dist/`.
- Отключать тесты/линт, чтобы «стало зелёным».
- Мержить с красным CI или без approve.
- Делать `rebase` чужой ветки.

Bootstrap-исключение (только до включения protection): первый коммит документации допускался
напрямую в `main`. Сейчас так нельзя — только PR.

## 3. CI — обязательный гейт

На каждый PR и push в `main`:

```bash
go vet ./...
go test -race ./...
go build ./...
pnpm --dir web install --frozen-lockfile
pnpm --dir web build
pnpm --dir web exec playwright test
```

PR не мержится, если хотя бы один шаг красный. Падающий тест — P0, а не «известная проблема».

## 4. Контракты, которые нельзя ломать

- **DTO:** `internal/httpapi/dto.go` ↔ `web/src/api/types.ts` — зеркало 1:1. Меняешь одно — меняешь
  второе и `docs/planning/04-database-design.md` в том же PR.
- **После 22:00** изменение полей API — только с approve Саши и Максима.
- **Идемпотентность:** каждая команда несёт `commandId`; дубликат не мутирует состояние.
- **Версии:** мутация только с `expectedVersion`; устаревшая → `409 stale_version`.
- **Мьютекс:** вся мутация комнаты под `mu`; никакого I/O под локом; медленный клиент отваливается,
  а не блокирует комнату.
- **SSE:** `seq` монотонный; `Last-Event-ID` догоняет журнал; промах буфера → `snapshot` с `reset`.
- **Ошибки:** домен возвращает `errors.Is`-ошибки, HTTP-слой маппит в коды из TRD §4.

Новые Go-зависимости запрещены без явного решения команды. Только stdlib.

## 5. Код-минимум

- Go: `gofmt`, без `panic` вне `main`, без `fmt.Println`, `context` первым аргументом.
- TS: `strict`, без `any`, `<script setup lang="ts">`, `v-html` запрещён.
- Сеть: только `web/src/api/client.ts`; SSE — только `web/src/composables/useRoom.ts`.
- Состояние комнаты — только на сервере. В `localStorage` максимум `lastRoomCode` и `lastName`.
- Никаких `setInterval`-опросов: источник обновлений — SSE.
- Комментарии — по делу, на русском или английском, без «TODO» без номера задачи.

## 6. Definition of Done задачи

- [ ] `go vet ./...` и `go test -race ./...` зелёные.
- [ ] `pnpm --dir web build` проходит.
- [ ] `pnpm --dir web exec playwright test` зелёный (или явно отмеченный ручной сценарий).
- [ ] Verification из `06-tasks.md` выполнен и приложен в PR.
- [ ] Новое поведение покрыто тестом (happy + негативный).
- [ ] Контракт синхронизирован (`types.ts` ↔ DTO), если менялся.
- [ ] PR ≤ ~300 строк, CI зелёный (approvals сейчас 0).

## 7. Координация

- Синки каждые 4 часа: **22:00, 02:00, 06:00, 10:00**. Формат: сделано / следующее / блокер.
- Застрял > 20 минут — пиши в PR/issue и переключайся, не сиди молча.
- Саша уходит в 00:00 — оставляет `handoff-night`: сделано / не сделано / где смотреть.
- Ночью (00:00–08:00) запрещены: смена контракта, рефакторинг чужой зоны, мерж без CI.
- **11:30 — freeze.** После — только README/тег, никакого кода.
- **Деплой = рестарт:** комнаты, чат и входы восстанавливаются из SQLite (`room_states`, `sessions`),
  SSE переподключается, `ready` сбрасывается. Всё равно не деплоить во время демо.

## 8. Текущее состояние

- Репозиторий: `sasha2004-art/quiet-signal-317` (public, remote настроен).
- **v0.5.0 в `main`:** Go API + SSE, Vue 3 UI в `web/`, e2e, автодеплой на VPS.
- Публично: `https://room.contestprod.ru`; DNS `room.contestprod.ru` → `195.2.80.245`,
  HTTPS Caddy + Let's Encrypt, HTTP/2, SSE без буферизации.
- Теги: `v0.3.0`, `v0.4.0`, `v0.5.0`; прототип — `ui-prototype-20261212`.
- **Branch protection:** PR-only, checks `backend` + `frontend`, force-push/удаление запрещены,
  approvals `0` (Sasha мержит сам).
- **Сделано:** core loop, host-only правила, ready/lost, launch, host transfer, replay/reconnect,
  F5/offline, идемпотентность, журнал, e2e (4), `scripts/verify.sh`, demo, чат, инвайты,
  постоянные комнаты, SQLite-персистентность комнат/сессий/каталога.
- **Известные долги:** fallback-видео; e2e room_full/404 и host disconnect; T5.5/T5.6;
  `ROOMS_PER_HOUR_PER_IP`/`TRUST_PROXY` не реализованы; `/log` без membership; `leave` без
  идемпотентности; Caddy/unit/`room-deploy` ставятся вручную.
- **v0.6 (ветка `research/yandex-games-api`):** Яндекс ID OAuth (вход, `you.account`,
  `participants[].avatarUrl`), живой парсинг сессионных игр Яндекс Игр (теги 177/957)
  с fallback-snapshot и кэшем в SQLite, UI-кнопка входа и фото-аватары.
  Нужен ревью Максима по `internal/httpapi`.
- **Вне MVP:** 3+ UI, mobile, admin mode.

Если сомневаешься между «сделать красиво» и «успеть к 11:30» — выбирай второе.
