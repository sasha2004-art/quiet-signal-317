# y_hack_11_12_2026

[![ci](https://github.com/sasha2004-art/y_hack_11_12_2026/actions/workflows/ci.yml/badge.svg)](https://github.com/sasha2004-art/y_hack_11_12_2026/actions/workflows/ci.yml)

Проект для хакатона (11.12.2026). Трек 1 «Социальные механики»: комната, из которой друзья
синхронно запускают одну игру из каталога Яндекс Игр.

## Документация

- [PRD](docs/planning/01-prd.md)
- [TRD](docs/planning/02-trd.md)
- [User Flow](docs/planning/03-user-flow.md)
- [Database Design](docs/planning/04-database-design.md)
- [Design System](docs/planning/05-design-system.md)
- [План задач](docs/planning/06-tasks.md)
- [Coding Conventions](docs/planning/07-coding-convention.md)
- [Roadmap 18 часов](docs/planning/08-roadmap.md)
- [Правила для агентов](AGENTS.md)

## Требования

| | Версия |
|---|---|
| Go | 1.23+ |
| Node.js | 22 LTS |
| pnpm | 12.15.0 (см. `packageManager` в `web/package.json`) |
| Браузер | Chrome 140+ / Яндекс Браузер 25+ |

## Запуск

```bash
cp .env.example .env        # значения по умолчанию; секреты не коммитим
make build                  # фронт + Go-бинарник со встроенной статикой
make run                    # http://127.0.0.1:8080
```

Проверка:

```bash
curl -s http://127.0.0.1:8080/api/healthz
# {"ok":true,"uptimeSec":...,"rooms":0,"streams":0}
```

Разработка фронта с hot-reload (второй терминал):

```bash
./bin/room                                # API на :8080
pnpm --dir web dev                        # http://127.0.0.1:5173, /api проксируется на :8080
```

Тесты и линт:

```bash
make test          # go vet ./... && go test -race ./...
pnpm --dir web build
```

## CI

На каждый PR и push в `main`: `go vet`, `go test -race`, `go build`, `pnpm install --frozen-lockfile`,
`pnpm build` (typecheck + Vite). Ветки и PR-флоу — в [`AGENTS.md`](AGENTS.md).

## Ограничения v0.1

- Состояние комнат — в памяти процесса: рестарт сервера их теряет.
- Одна нода, без Redis и горизонтального масштабирования.
- Yandex ID, персистентность и 3+ участников — в roadmap.
