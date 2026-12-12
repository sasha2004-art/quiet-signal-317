SHELL := /bin/bash

-include .env
export

GO  ?= go
BIN ?= bin/room

.PHONY: help build run test vet fmt clean

help:
	@echo "make build  — собрать Go-бинарник (UI пока отдаёт maintenance-страницу)"
	@echo "make run    — сборка и запуск на \$${ADDR:-127.0.0.1:8080}"
	@echo "make test   — go vet + go test -race"
	@echo "make clean  — удалить bin/"

build: build-go

build-go:
	mkdir -p bin
	$(GO) build -trimpath -o $(BIN) ./cmd/server

run: build
	./$(BIN)

test: vet
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w $$(find . -name '*.go')

clean:
	rm -rf bin
