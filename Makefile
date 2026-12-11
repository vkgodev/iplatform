# Makefile
.DEFAULT_GOAL := help
SHELL := /bin/bash

# Загружаем .env, чтобы $(POSTGRES_*) были доступны в
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

COMPOSE := docker compose

.PHONY: help
help: ## Показать список команд
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: up
up: ## Поднять Postgres в фоне
	$(COMPOSE) up -d
	@echo "→ Postgres: localhost:$${POSTGRES_PORT:-5432} (user=$${POSTGRES_USERNAME}, db=$${POSTGRES_DATABASE})"

.PHONY: down
down: ## Остановить Postgres (данные сохраняются)
	$(COMPOSE) down

.PHONY: reset
reset: ## Снести Postgres вместе с данными (осторожно!)
	$(COMPOSE) down -v

.PHONY: ps
ps: ## Статус контейнеров
	$(COMPOSE) ps

.PHONY: logs
logs: ## Логи Postgres (Ctrl+C для выхода)
	$(COMPOSE) logs -f postgres

.PHONY: psql
psql: ## Открыть psql внутри контейнера
	$(COMPOSE) exec postgres psql -U $${POSTGRES_USERNAME} -d $${POSTGRES_DATABASE}

.PHONY: run
run: ## Запустить приложение (go run)
	go run ./cmd/api

.PHONY: build
build: ## Собрать бинарь в ./bin/api
	@mkdir -p bin
	go build -o bin/api ./cmd/api

.PHONY: tidy
tidy: ## go mod tidy
	go mod tidy

.PHONY: test
test: ## Прогнать тесты
	go test ./... -race -count=1

.PHONY: lint
lint: ## go vet (минимум, без внешних линтеров)
	go vet ./...

.PHONY: clean
clean: ## Удалить собранные бинари
	rm -rf bin/