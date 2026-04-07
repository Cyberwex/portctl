BINARY_NAME := portctl
MODULE := github.com/Cyberwex/portctl
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -s -w \
	-X $(MODULE)/cmd/portctl.version=$(VERSION) \
	-X $(MODULE)/cmd/portctl.commit=$(COMMIT) \
	-X $(MODULE)/cmd/portctl.buildDate=$(BUILD_DATE)

.PHONY: all build install test lint fmt vet clean run-scan run-watch completions help

all: lint test build ## Run lint, test, and build

build: ## Build binary
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY_NAME) ./cmd/portctl

install: ## Install to $GOPATH/bin
	go install -ldflags "$(LDFLAGS)" ./cmd/portctl

test: ## Run tests
	go test -race -coverprofile=coverage.out ./...

test-verbose: ## Run tests with verbose output
	go test -race -v -coverprofile=coverage.out ./...

coverage: test ## Show test coverage in browser
	go tool cover -html=coverage.out

lint: ## Run linter
	golangci-lint run ./...

fmt: ## Format code
	gofmt -s -w .
	goimports -w .

vet: ## Run go vet
	go vet ./...

clean: ## Clean build artifacts
	rm -rf bin/ coverage.out

run-scan: build ## Build and run scan
	./bin/$(BINARY_NAME) scan

run-watch: build ## Build and run watch
	./bin/$(BINARY_NAME) watch

completions: build ## Generate shell completions
	mkdir -p completions
	./bin/$(BINARY_NAME) completion bash > completions/portctl.bash
	./bin/$(BINARY_NAME) completion zsh > completions/_portctl
	./bin/$(BINARY_NAME) completion fish > completions/portctl.fish

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

.DEFAULT_GOAL := help

hooks: ## Install git pre-commit hooks
	cp scripts/pre-commit .git/hooks/pre-commit
	chmod +x .git/hooks/pre-commit
	@echo "Pre-commit hook installed."