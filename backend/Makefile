# Makefile do backend Didax (SPEC-001).
#
# Go fora do PATH? make test GO=$$HOME/.local/go/bin/go

GO ?= go
BIN := bin/api
PKG := ./...
MONGO_TEST_URI ?= mongodb://didax:didax-dev@localhost:27028/?authSource=admin
# Chave Ed25519 local dos access tokens (SPEC-002). Fica fora do git (.gitignore: data/*.pem).
JWT_KEY_FILE ?= ../data/jwt-ed25519.pem
# Mock da Anthropic (SPEC-004 NF-11): a API local chama só ele.
MOCK_AI_ADDR ?= 127.0.0.1:8099
MOCK_AI_ENV := ANTHROPIC_API_KEY=mock-local ANTHROPIC_BASE_URL=http://$(MOCK_AI_ADDR) AI_ALLOW_REAL_CALLS=false

.DEFAULT_GOAL := help

.PHONY: help build run run-jwt run-mock-ai run-jwt-mock test test-integration test-e2e check-traceability lint mongo-up mongo-down jwt-key

help: ## Lista os alvos
	@grep -hE '^[a-z-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

build: ## Compila a API em bin/api
	$(GO) build -o $(BIN) ./cmd/api

run: mongo-up jwt-key ## Sobe a API contra o Mongo local
	ENV=local AUTH_MODE=dev MONGO_URI=$(MONGO_TEST_URI) JWT_PRIVATE_KEY_FILE=$(JWT_KEY_FILE) $(GO) run ./cmd/api

run-jwt: mongo-up jwt-key ## Sobe a API com autenticação por token (como em produção)
	ENV=local AUTH_MODE=jwt MONGO_URI=$(MONGO_TEST_URI) JWT_PRIVATE_KEY_FILE=$(JWT_KEY_FILE) $(GO) run ./cmd/api

run-mock-ai: ## Sobe o mock da Anthropic em 127.0.0.1:8099 (nada sai da máquina)
	$(GO) run ./cmd/mock-anthropic -addr $(MOCK_AI_ADDR)

run-jwt-mock: mongo-up jwt-key ## Sobe a API como run-jwt, com a IA no mock (rode make run-mock-ai antes)
	ENV=local AUTH_MODE=jwt MONGO_URI=$(MONGO_TEST_URI) JWT_PRIVATE_KEY_FILE=$(JWT_KEY_FILE) $(MOCK_AI_ENV) $(GO) run ./cmd/api

jwt-key: ## Gera a chave Ed25519 local, se ainda não existir
	@test -f $(JWT_KEY_FILE) || { mkdir -p $(dir $(JWT_KEY_FILE)) && openssl genpkey -algorithm Ed25519 -out $(JWT_KEY_FILE) && chmod 600 $(JWT_KEY_FILE) && echo "chave gerada em $(JWT_KEY_FILE)"; }

test: ## Testes de unidade (os de integração são pulados sem MONGO_TEST_URI)
	$(GO) test $(PKG)

test-integration: mongo-up ## Todos os testes, inclusive contra o Mongo local
	MONGO_TEST_URI=$(MONGO_TEST_URI) $(GO) test -count=1 $(PKG)

test-e2e: mongo-up ## Só os testes de ponta a ponta da API (cmd/api/e2e), contra o Mongo local
	MONGO_TEST_URI=$(MONGO_TEST_URI) $(GO) test -count=1 ./cmd/api/e2e/...

check-traceability: ## Confere a rastreabilidade de todas as specs contra a spec e os testes
	python3 -I ../scripts/check-traceability.py ../specs/0*/

lint: ## gofmt e go vet
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt pendente:"; echo "$$out"; exit 1; fi
	$(GO) vet $(PKG)

mongo-up: ## Sobe o Mongo local (127.0.0.1:27028) e espera ficar saudável
	docker compose up -d --wait mongo

mongo-down: ## Para o Mongo local (mantém o volume)
	docker compose stop mongo
