SHELL := /bin/bash

-include .env
export

GO        ?= go
PNPM      ?= pnpm
BIN       ?= bin/room
WEB_DIR   ?= web
EMBED_DIR ?= internal/httpapi/dist

.PHONY: help build web build-go run test vet fmt clean e2e e2e-install demo-video test-video

help:
	@echo "make build   — собрать фронт и Go-бинарник"
	@echo "make run     — сборка и запуск на \$${ADDR:-127.0.0.1:8080}"
	@echo "make test    — go vet + go test -race"
	@echo "make e2e     — Playwright (2 контекста + offline)"
	@echo "make demo-video — записать fallback-видео в docs/demo-fallback.mp4"
	@echo "make test-video — записать видео ошибок/восстановления в docs/test-errors.mp4"
	@echo "make web     — pnpm install + build + копирование в embed"
	@echo "make clean   — удалить bin/, web/dist"

build: web build-go

web:
	$(PNPM) --dir $(WEB_DIR) install --frozen-lockfile
	$(PNPM) --dir $(WEB_DIR) build
	rm -rf $(EMBED_DIR)
	mkdir -p $(EMBED_DIR)
	touch $(EMBED_DIR)/.gitkeep
	cp -r $(WEB_DIR)/dist/. $(EMBED_DIR)/

build-go:
	mkdir -p bin
	$(GO) build -trimpath -o $(BIN) ./cmd/server

run: build
	./$(BIN)

test: vet
	$(GO) test -race ./...

e2e-install:
	$(PNPM) --dir $(WEB_DIR) exec playwright install chromium

e2e: e2e-install
	$(PNPM) --dir $(WEB_DIR) exec playwright test

demo-video: build
	cd $(WEB_DIR) && node scripts/record-demo.mjs

test-video: build
	cd $(WEB_DIR) && node scripts/record-errors.mjs

vet:
	$(GO) vet ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './$(WEB_DIR)/*')

clean:
	rm -rf bin $(WEB_DIR)/dist
