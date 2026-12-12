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
6. UI-прототип удалён: визуальный эталон — `docs/design/ui-reference.md` + скриншоты.

Если задачи нет в `06-tasks.md` — **не начинай**: сначала заведи её (issue + PR в план).

## 1. Роли и зоны владения

| Зона | Владелец | Правило |
|---|---|---|
| `internal/room/*` кроме `events.go`, `streams.go` | Максим | не править без его approve |
| `internal/room/events.go`, `streams.go` | Саша | контракт SSE-шины |
| `internal/httpapi/*` кроме `dto.go`, `errors.go`, `sse.go` | Максим | — |
| `internal/httpapi/dto.go`, `errors.go`, `sse.go` | Саша | изменения только вместе с `web/src/api/types.ts` (после возврата UI) |
| `internal/catalog/*` | Максим | — |
| `web/**` | Лена (после пересборки) | сейчас каталог удалён; эталон — `docs/design/ui-reference.md` |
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
```

PR не мержится, если хотя бы один шаг красный. Падающий тест — P0, а не «известная проблема».
Когда UI вернётся, добавятся `pnpm build` и Playwright, а required check `frontend` — обратно.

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
- TS (когда UI вернётся): `strict`, без `any`, `<script setup lang="ts">`, `v-html` запрещён.
- Сеть: только `web/src/api/client.ts`; SSE — только `web/src/api/sse.ts`.
- Состояние комнаты — только на сервере. В `localStorage` максимум `lastRoomCode` и `lastName`.
- Никаких `setInterval`-опросов: источник обновлений — SSE.
- Комментарии — по делу, на русском или английском, без «TODO» без номера задачи.

## 6. Definition of Done задачи

- [ ] `go vet ./...` и `go test -race ./...` зелёные.
- [ ] `pnpm --dir web build` проходит.
- [ ] Verification из `06-tasks.md` выполнен и приложен в PR.
- [ ] Новое поведение покрыто тестом (happy + негативный).
- [ ] Контракт синхронизирован (`types.ts` ↔ DTO), если менялся.
- [ ] PR ≤ ~300 строк, CI зелёный, 1 approve.

## 7. Координация

- Синки каждые 4 часа: **22:00, 02:00, 06:00, 10:00**. Формат: сделано / следующее / блокер.
- Застрял > 20 минут — пиши в PR/issue и переключайся, не сиди молча.
- Саша уходит в 00:00 — оставляет `handoff-night`: сделано / не сделано / где смотреть.
- Ночью (00:00–08:00) запрещены: смена контракта, рефакторинг чужой зоны, мерж без CI.
- **11:30 — freeze.** После — только README/тег, никакого кода.
- **Деплой = рестарт = потеря комнат.** Не деплоить во время демо.

## 8. Текущее состояние

- Репозиторий: `sasha2004-art/quiet-signal-317` (remote настроен).
- **Backend и CI в `main`:** Go-сервер (`/api/healthz`, embed, maintenance-страница), Makefile
  (`build/run/test`), workflow `ci.yml`: job **backend**.
- **UI-прототип удалён** 12.12.2026 для переписывания. Эталон — `docs/design/ui-reference.md`
  + `docs/design/home.png` / `room.png`; полный код — тег **`ui-prototype-20261212`**.
- Домен: `room.contestprod.ru` → `195.2.80.245` (DNS-only). HTTPS поднят: Caddy + Let's Encrypt.
- **Деплой:** merge в `main` → `deploy.yml` → `rsync` + `sudo /usr/local/bin/room-deploy`
  (healthcheck + rollback). Публично: `https://room.contestprod.ru` (maintenance), `/api/healthz`.
- `.env` — локально, `600`, в `.gitignore`; в репозитории только `.env.example`.
- **Репозиторий public.** Branch protection на `main` включён: PR-only, обязательный check
  `backend`, запрещены force-push и удаление. Approvals пока `0` (Sasha мержит сам),
  поднимем до `1` после первого общего синка.
- Следующее: либо пересборка UI по `ui-reference.md`, либо Phase 1 (домен комнаты) — по решению команды.

Если сомневаешься между «сделать красиво» и «успеть к 11:30» — выбирай второе.
