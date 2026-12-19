# Makefile do backend Didax.
#
# Go instalado fora do PATH padrão? Aponte GO:
#   make test GO=$HOME/.local/go/bin/go

GO ?= go
BIN := bin/api
PKG := ./...

# Porta e URI usadas pelos alvos de conveniência.
MONGO_TEST_PORT ?= 27019
MONGO_TEST_URI  ?= mongodb://localhost:$(MONGO_TEST_PORT)

.DEFAULT_GOAL := help

.PHONY: help
help: ## Lista os alvos disponíveis
	@grep -hE '^[a-z-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

.PHONY: build
build: ## Compila a API em bin/api
	$(GO) build -o $(BIN) ./cmd/api

.PHONY: run
run: ## Sobe a API contra o MongoDB local (Claude via .env)
	@mkdir -p ../data
	@test -f ../data/jwt-ed25519.pem || openssl genpkey -algorithm Ed25519 -out ../data/jwt-ed25519.pem
	AUTH_MODE=jwt JWT_PRIVATE_KEY_FILE=../data/jwt-ed25519.pem MONGO_URI=mongodb://didax:didax-dev@localhost:27017/?authSource=admin $(GO) run ./cmd/api

.PHONY: run-mongo
run-mongo: run ## Alias de run

.PHONY: test
test: ## Roda os testes (os de integração do Mongo são pulados)
	$(GO) test $(PKG)

.PHONY: test-integration
test-integration: mongo-up ## Roda todos os testes, inclusive os de integração
	MONGO_URI=$(MONGO_TEST_URI) $(GO) test -count=1 $(PKG)

.PHONY: cover
cover: ## Gera e exibe o relatório de cobertura (com MONGO_URI para incluir o adapter mongo)
	@if [ -z "$$MONGO_URI" ]; then \
		echo "aviso: sem MONGO_URI o pacote mongo fica em 0% e o total cai abaixo de 90%"; \
		echo "       ex.: make mongo-up && MONGO_URI=$(MONGO_TEST_URI) make cover"; \
	fi
	$(GO) test -coverprofile=coverage.out $(PKG)
	$(GO) tool cover -func=coverage.out | tail -1
	$(GO) tool cover -html=coverage.out

.PHONY: check
check: ## Verifica formatação, build, vet e testes
	@test -z "$$(gofmt -l . | tee /dev/stderr)" || (echo "arquivos fora do gofmt"; exit 1)
	$(GO) build $(PKG)
	$(GO) vet $(PKG)
	$(GO) test $(PKG)

.PHONY: tidy
tidy: ## Normaliza go.mod e go.sum
	$(GO) mod tidy

.PHONY: mongo-up
mongo-up: ## Sobe um MongoDB efêmero para os testes de integração
	@docker ps --filter name=didax-mongo-test --format '{{.Names}}' | grep -q didax-mongo-test \
		|| docker run -d --rm --name didax-mongo-test -p $(MONGO_TEST_PORT):27017 mongo:7 >/dev/null
	@echo "aguardando o mongodb responder..."
	@for i in $$(seq 1 30); do \
		docker exec didax-mongo-test mongosh --quiet --eval 'db.runCommand({ping:1})' >/dev/null 2>&1 && exit 0; \
		sleep 1; \
	done; \
	echo "mongodb não respondeu em 30s"; exit 1

.PHONY: mongo-down
mongo-down: ## Encerra o MongoDB de teste
	-docker stop didax-mongo-test

.PHONY: clean
clean: ## Remove artefatos de build
	rm -rf bin coverage.out
