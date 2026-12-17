.PHONY: help format lint vet test build architecture hooks-install

.DEFAULT_GOAL := help

help: ## List the local-dev verbs
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-14s %s\n", $$1, $$2}'

format: ## Format the code with gofumpt
	go tool gofumpt -w .

lint: ## Run golangci-lint
	go tool golangci-lint run --timeout 5m ./...

vet: ## Run go vet
	go vet ./...

test: ## Run the tests with the race detector
	go test -race -count=1 ./...

build: ## Build the timeline command into bin/
	go build -o bin/timeline ./cmd/timeline

architecture: ## Check the package layout against .typology/typology.yaml
	go run github.com/behaviorengineering/typology/cmd/typology@v0.2.27 validate .

hooks-install: ## Install the Lefthook git hooks
	@command -v lefthook >/dev/null 2>&1 || { \
		if command -v brew >/dev/null 2>&1; then brew install lefthook; \
		else go install github.com/evilmartians/lefthook@latest; fi; }
	@command -v lefthook >/dev/null 2>&1 || { echo "lefthook not on PATH; add $$(go env GOPATH)/bin"; exit 1; }
	lefthook install
