# room

[![ci](https://github.com/sasha2004-art/quiet-signal-317/actions/workflows/ci.yml/badge.svg)](https://github.com/sasha2004-art/quiet-signal-317/actions/workflows/ci.yml)

Проект для хакатона (11.12.2026). Трек 1 «Социальные механики»: комната, из которой друзья
синхронно запускают одну игру из каталога Яндекс Игр.

**Демо:** https://room.contestprod.ru (пока maintenance-страница: UI пересобирается)

## Документация

- [PRD](docs/planning/01-prd.md)
- [TRD](docs/planning/02-trd.md)
- [User Flow](docs/planning/03-user-flow.md)
- [Database Design](docs/planning/04-database-design.md)
- [Исходная дизайн-концепция](docs/planning/05-design-system.md) (тёмная, заменена)
- [План задач](docs/planning/06-tasks.md)
- [Coding Conventions](docs/planning/07-coding-convention.md)
- [Roadmap 18 часов](docs/planning/08-roadmap.md)
- **[UI Reference — актуальный макет](docs/design/ui-reference.md)** + скриншоты
- [Правила для агентов](AGENTS.md)

## Требования

| | Версия |
|---|---|
| Go | 1.23+ |
| Браузер | Chrome 140+ / Яндекс Браузер 25+ |

Node/pnpm временно не нужны: фронтенд удалён для переписывания.

## Запуск

```bash
cp .env.example .env        # значения по умолчанию; секреты не коммитим
make build
make run                    # http://127.0.0.1:8080
```

Проверка:

```bash
curl -s http://127.0.0.1:8080/api/healthz
# {"ok":true,"uptimeSec":...,"rooms":0,"streams":0}
curl -s http://127.0.0.1:8080/ | head
# maintenance-страница до возвращения UI
```

Тесты и линт:

```bash
make test          # go vet ./... && go test -race ./...
```

## UI

Фронтенд-прототип («Frutiger Metro») удалён из `main` 12.12.2026, чтобы переписать его на реальном
API без фейкового состояния. Сохранено:

- визуальный референс: [`docs/design/ui-reference.md`](docs/design/ui-reference.md);
- скриншоты: [`docs/design/home.png`](docs/design/home.png), [`docs/design/room.png`](docs/design/room.png);
- полный код прототипа: git-тег **`ui-prototype-20261212`**.

До пересборки сервер отдаёт maintenance-страницу, `/api/healthz` работает.

## CI

На каждый PR и push в `main`: `go vet`, `go test -race`, `go build`.
Ветки и PR-флоу — в [`AGENTS.md`](AGENTS.md).

## Деплой

Merge в `main` → `.github/workflows/deploy.yml` → CI → сборка статического бинарника → `rsync` на VPS →
`sudo /usr/local/bin/room-deploy` (атомарная подмена + healthcheck + rollback) → smoke-тест
`https://room.contestprod.ru/api/healthz`.

Конфигурация сервера хранится в [`deploy/`](deploy/): Caddyfile, systemd unit, скрипт активации.
Секреты GitHub: `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`, `VPS_KNOWN_HOSTS`; variable `ROOM_DOMAIN`.

**Ограничение:** деплой перезапускает сервис, комнаты в памяти теряются. Не деплоить во время демо;
за 60 минут до защиты — freeze `main`.

## Ограничения v0.1

- Состояние комнат — в памяти процесса: рестарт сервера их теряет.
- Одна нода, без Redis и горизонтального масштабирования.
- Yandex ID, персистентность и 3+ участников — в roadmap.
- UI пока отсутствует: отдаётся maintenance-страница.
