SHELL := /bin/sh

GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOLANGCI_LINT_CACHE ?= $(CURDIR)/.cache/golangci-lint
GOFLAGS ?= -mod=readonly
TEST_FLAGS ?= -count=1 -shuffle=on
LINT_FLAGS ?= --config .golangci.yml

.PHONY: build test lint ci fmt tidy

build:
	$(GO) build ./...

test:
	$(GO) test $(TEST_FLAGS) ./...

lint:
	mkdir -p $(GOLANGCI_LINT_CACHE)
	GOLANGCI_LINT_CACHE=$(GOLANGCI_LINT_CACHE) $(GOLANGCI_LINT) run $(LINT_FLAGS)

ci: lint test build

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy
