GO ?= go

.PHONY: test run
test:
	$(GO) test ./...

run:
	MONGO_URI=mongodb://didax:didax-dev@localhost:27017/?authSource=admin MONGO_DB=didax_v2 $(GO) run ./cmd/api
