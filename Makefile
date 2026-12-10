APP_NAME ?= taskflow
CMD_DIR  ?= ./cmd/api
BIN_DIR  ?= ./bin
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS  ?= -s -w -X main.version=$(VERSION)

.PHONY: all build run test lint clean help

all: lint test build

build: ## Собрать бинарный файл
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP_NAME) $(CMD_DIR)

run: ## Запустить приложение из исходников
	go run $(CMD_DIR)

test: ## Запустить тесты с детектором гонок
	go test -race -v ./...

lint: ## Проверить код (go vet и golangci-lint, если установлен)
	go vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then golangci-lint run; fi

clean: ## Удалить собранные артефакты
	rm -rf $(BIN_DIR)

help: ## Показать список команд
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-10s %s\n", $$1, $$2}'
