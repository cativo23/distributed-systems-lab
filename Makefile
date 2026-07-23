# distributed-systems-lab — developer tasks
GO ?= go

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: test
test: ## Run all tests under the race detector
	$(GO) test -race ./...

.PHONY: cover
cover: ## Run tests with coverage and open an HTML report
	$(GO) test -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o cover.html
	@echo "coverage report: cover.html"

.PHONY: vet
vet: ## Run go vet
	$(GO) vet ./...

.PHONY: fmt
fmt: ## Format the codebase
	$(GO) fmt ./...

.PHONY: fmtcheck
fmtcheck: ## Fail if any file is not gofmt-clean
	@test -z "$$(gofmt -l . | tee /dev/stderr)" || (echo "run 'make fmt'"; exit 1)

.PHONY: check
check: fmtcheck vet test ## Format-check, vet, and test — the pre-commit gate

.PHONY: build
build: ## Build all packages
	$(GO) build ./...
