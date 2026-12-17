# Autumn developer tasks. Run `make help` for the list.

SHELL := /usr/bin/env bash
.SHELLFLAGS := -euo pipefail -c
.DEFAULT_GOAL := help
MAKEFLAGS += --no-print-directory

BINARY  := autumn
MODULE  := github.com/uuhnaut69/autumn
BIN_DIR := $(CURDIR)/bin

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X $(MODULE)/internal/version.version=$(VERSION)

# golangci-lint is installed as a pinned binary (not via `go tool`) as
# recommended upstream. Bump this together with the CI workflow.
GOLANGCI_LINT_VERSION := v2.16.0
GOLANGCI_LINT := $(BIN_DIR)/golangci-lint

ARGS ?=

##@ General

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Usage: make \033[36m<target>\033[0m\n"} \
		/^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2 } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)

.PHONY: tools
tools: $(GOLANGCI_LINT) ## Install pinned dev tools and git hooks
	go mod download
	go tool lefthook install

$(GOLANGCI_LINT): Makefile
	GOBIN=$(BIN_DIR) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	@touch $@

##@ Development

.PHONY: fmt
fmt: $(GOLANGCI_LINT) ## Format code (gofumpt + goimports)
	$(GOLANGCI_LINT) fmt ./...

.PHONY: fmt-check
fmt-check: $(GOLANGCI_LINT) ## Fail if any file is not formatted
	$(GOLANGCI_LINT) fmt --diff ./...

.PHONY: lint
lint: $(GOLANGCI_LINT) ## Run linters
	$(GOLANGCI_LINT) run ./...

.PHONY: lint-fix
lint-fix: $(GOLANGCI_LINT) ## Run linters and apply automatic fixes
	$(GOLANGCI_LINT) run --fix ./...

.PHONY: test
test: ## Run unit tests with the race detector
	go test -race -shuffle=on -count=1 ./...

.PHONY: e2e
e2e: ## Build generated projects with a real JDK (local only: JDK 25 on PATH, network)
	go test -tags e2e -count=1 -timeout 60m -parallel 4 -v ./test/e2e/...

.PHONY: cover
cover: ## Run tests with coverage and print a summary
	go test -race -shuffle=on -count=1 -covermode=atomic -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1

.PHONY: vuln
vuln: ## Scan for known vulnerabilities
	go tool govulncheck ./...

.PHONY: tidy
tidy: ## Tidy and verify go.mod / go.sum
	go mod tidy
	go mod verify

.PHONY: check
check: fmt-check lint test vuln ## Run everything CI runs

##@ Build

.PHONY: build
build: ## Build the binary into ./bin
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY) ./cmd/$(BINARY)

.PHONY: run
run: ## Run the CLI (pass arguments with ARGS="...")
	go run ./cmd/$(BINARY) $(ARGS)

.PHONY: clean
clean: ## Remove build and coverage output
	rm -rf $(BIN_DIR) coverage.out
