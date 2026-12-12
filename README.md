# room

[![ci](https://github.com/sasha2004-art/quiet-signal-317/actions/workflows/ci.yml/badge.svg)](https://github.com/sasha2004-art/quiet-signal-317/actions/workflows/ci.yml)

Проект для хакатона (11.12.2026). Трек 1 «Социальные механики»: комната, из которой друзья
синхронно запускают одну игру из каталога Яндекс Игр.

**Демо:** https://room.contestprod.ru

## Документация

- [PRD](docs/planning/01-prd.md)
- [TRD](docs/planning/02-trd.md)
- [User Flow](docs/planning/03-user-flow.md)
- [Database Design](docs/planning/04-database-design.md)
- [Исходная дизайн-концепция](docs/planning/05-design-system.md) (заменена)
- [План задач](docs/planning/06-tasks.md)
- [Coding Conventions](docs/planning/07-coding-convention.md)
- [Roadmap 18 часов](docs/planning/08-roadmap.md)
- **[UI Reference — макет «Frutiger Metro»](docs/design/ui-reference.md)**
- [Демо-сценарий на 3–5 минут](docs/demo.md)
- [Скрипт проверки идемпотентности](scripts/verify.sh)
- [Правила для агентов](AGENTS.md)

## Требования

| | Версия |
|---|---|
| Go | 1.23+ |
| Node.js | 22 LTS |
| pnpm | 12.15.0 (`web/package.json` → `packageManager`) |
| Браузер | Chrome 140+ / Яндекс Браузер 25+ |

## Запуск

```bash
cp .env.example .env        # значения по умолчанию; секреты не коммитим
make build                  # frontend + Go-бинарник со встроенной статикой
make run                    # http://127.0.0.1:8080
```

Проверка:

```bash
curl -s http://127.0.0.1:8080/api/healthz
# {"ok":true,"uptimeSec":...,"rooms":0,"streams":0}
```

Фронт с hot-reload (второй терминал):

```bash
./bin/room                 # API на :8080
pnpm --dir web dev         # http://127.0.0.1:5173, /api проксируется на :8080
```

Тесты:

```bash
make test                  # go vet ./... && go test -race ./...
make e2e                   # Playwright: 2 контекста + offline
pnpm --dir web build       # typecheck + Vite
```

Проверка идемпотентности на живом стенде:

```bash
./scripts/verify.sh
BASE_URL=https://room.contestprod.ru ./scripts/verify.sh
```

## UI

Актуальный интерфейс — «Frutiger Metro»: жёлтый фон, чёрные обводки, карусель игр, нижний док
участников. Собран заново на реальном API и SSE, без локального состояния и фейковых участников.

- визуальный референс: [`docs/design/ui-reference.md`](docs/design/ui-reference.md);
- скриншоты: [`home.png`](docs/design/home.png), [`room.png`](docs/design/room.png),
  [`v03-launched.png`](docs/design/v03-launched.png);
- прототип до переписывания: git-тег **`ui-prototype-20261212`**.

Что уже работает: создание/вход по ссылке, выбор игры хостом, ready, запуск, инвайт, журнал событий,
восстановление SSE после F5/reconnect, отображение `lost`/`connected`.

## CI

На каждый PR и push в `main`:

- `backend`: `go vet`, `go test -race`, `go build`;
- `frontend`: `pnpm install --frozen-lockfile`, `pnpm build` (typecheck + Vite),
  Playwright e2e (2 контекста + offline).

Ветки и PR-флоу — в [`AGENTS.md`](AGENTS.md).

## Деплой

Merge в `main` → `.github/workflows/deploy.yml` → CI → сборка фронта и статического бинарника →
`rsync` на VPS → `sudo /usr/local/bin/room-deploy` (атомарная подмена + healthcheck + rollback) →
smoke-тест `https://room.contestprod.ru/api/healthz`.

Конфигурация сервера хранится в [`deploy/`](deploy/): Caddyfile, systemd unit, скрипт активации.
Секреты GitHub: `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`, `VPS_KNOWN_HOSTS`; variable `ROOM_DOMAIN`.

**Ограничение:** деплой перезапускает сервис, комнаты в памяти теряются. Не деплоить во время демо;
за 60 минут до защиты — freeze `main`.

## Ограничения v0.1

- Состояние комнат — в памяти процесса: рестарт сервера их теряет.
- Одна нода, без Redis и горизонтального масштабирования.
- Yandex ID, персистентность и 3+ участников — в roadmap.
- Admin mode, кик и форс-старт из прототипа в MVP не входят.
