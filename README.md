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

## Деплой

Merge в `main` → `.github/workflows/deploy.yml` → CI → сборка статического бинарника → `rsync` на VPS →
`sudo /usr/local/bin/room-deploy` (атомарная подмена + healthcheck + rollback) → smoke-тест
`https://room.contestprod.ru/api/healthz`.

Конфигурация сервера хранится в [`deploy/`](deploy/): Caddyfile, systemd unit, скрипт активации.
Секреты GitHub: `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`, `VPS_KNOWN_HOSTS`; variable `ROOM_DOMAIN`.

**Ограничение:** деплой перезапускает сервис, комнаты в памяти теряются. Не деплоить во время демо;
за 60 минут до защиты — freeze `main`.

## Troubleshooting

### `ERR_PNPM_META_FETCH_FAIL` / `registry.npmmirror.com`

Проект фиксирует registry в [`web/.npmrc`](web/.npmrc) — глобальный `~/.npmrc` (npmmirror и т.п.)
переопределяется. Если зеркало уже успело закэшировать битые метаданные:

```bash
pnpm store prune
rm -rf ~/.cache/pnpm/metadata
pnpm --dir web install --frozen-lockfile
```

Если `registry.npmjs.org` недоступен из вашей сети, переопределите registry **только для команды**,
не коммитя локальный `.npmrc`:

```bash
NPM_CONFIG_REGISTRY=https://<рабочее-зеркало>/ pnpm --dir web install --frozen-lockfile
```

### `pnpm is running through Node.js because the script that installs its native binary was skipped`

Это предупреждение о самом pnpm, не об ошибке установки. Проверьте, что скрипты не выключены,
и переустановите pnpm:

```bash
npm config get ignore-scripts   # должно быть false
npm i -g pnpm@12.15.0
```

## Ограничения v0.1

- Состояние комнат — в памяти процесса: рестарт сервера их теряет.
- Одна нода, без Redis и горизонтального масштабирования.
- Yandex ID, персистентность и 3+ участников — в roadmap.
