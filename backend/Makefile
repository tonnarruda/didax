# Makefile do backend Didax (SPEC-001).
#
# Go fora do PATH? make test GO=$$HOME/.local/go/bin/go

GO ?= go
BIN := bin/api
PKG := ./...
MONGO_TEST_URI ?= mongodb://didax:didax-dev@localhost:27028/?authSource=admin

.DEFAULT_GOAL := help

.PHONY: help build run test test-integration lint mongo-up mongo-down

help: ## Lista os alvos
	@grep -hE '^[a-z-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

build: ## Compila a API em bin/api
	$(GO) build -o $(BIN) ./cmd/api

run: mongo-up ## Sobe a API contra o Mongo local
	ENV=local AUTH_MODE=dev MONGO_URI=$(MONGO_TEST_URI) $(GO) run ./cmd/api

test: ## Testes de unidade (os de integração são pulados sem MONGO_TEST_URI)
	$(GO) test $(PKG)

test-integration: mongo-up ## Todos os testes, inclusive contra o Mongo local
	MONGO_TEST_URI=$(MONGO_TEST_URI) $(GO) test -count=1 $(PKG)

lint: ## gofmt e go vet
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt pendente:"; echo "$$out"; exit 1; fi
	$(GO) vet $(PKG)

mongo-up: ## Sobe o Mongo local (127.0.0.1:27028) e espera ficar saudável
	docker compose up -d --wait mongo

mongo-down: ## Para o Mongo local (mantém o volume)
	docker compose stop mongo
