SHELL := /bin/sh
GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOLANGCI_LINT_CACHE ?= $(CURDIR)/.cache/golangci-lint
GOFLAGS ?= -mod=readonly
TEST_FLAGS ?= -count=1 -shuffle=on -race
LINT_FLAGS ?= --config .golangci.yml

.PHONY: build test test-short lint ci fmt tidy run migrate migrate-down

build:
	$(GO) build $(GOFLAGS) -o bin/server ./cmd/server

test:
	$(GO) test $(TEST_FLAGS) ./...

test-short:
	$(GO) test $(TEST_FLAGS) -short ./...

lint:
	mkdir -p $(GOLANGCI_LINT_CACHE) && \
	GOLANGCI_LINT_CACHE=$(GOLANGCI_LINT_CACHE) $(GOLANGCI_LINT) run $(LINT_FLAGS)

ci: lint test build

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy

run:
	$(GO) run ./cmd/server

migrate:
	$(GO) run ./cmd/server -migrate-only

migrate-down:
	$(GO) run ./cmd/server -migrate-down
