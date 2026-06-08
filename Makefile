# Makefile - redq
# Version variables injected at build time via ldflags.

BINARY      := redq
PKG         := github.com/Izura21/redq
CMD         := ./cmd/redq
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT      ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE        ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || echo "unknown")
LDFLAGS     := -s -w \
	-X main.version=$(VERSION) \
	-X main.commit=$(COMMIT) \
	-X main.date=$(DATE)

.PHONY: all build run test cover lint fmt vet gosec govulncheck clean tidy

all: build

build: ## Build the binary
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) $(CMD)

run: build ## Build then run ( make run ARGS="hot golang --limit 5" )
	./$(BINARY) $(ARGS)

test: ## Run the tests
	go test -race -cover ./...

cover: ## HTML coverage report
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

fmt: ## Format the code
	gofmt -w .
	@command -v goimports >/dev/null 2>&1 && goimports -w . || true

vet: ## go vet
	go vet ./...

lint: fmt vet ## gofmt + vet + format check
	@test -z "$$(gofmt -l .)" || (echo "Unformatted files:"; gofmt -l .; exit 1)

gosec: ## Static security analysis
	@command -v gosec >/dev/null 2>&1 && gosec ./... || echo "gosec not installed (go install github.com/securego/gosec/v2/cmd/gosec@latest)"

govulncheck: ## Check for known vulnerabilities
	@command -v govulncheck >/dev/null 2>&1 && govulncheck ./... || echo "govulncheck not installed (go install golang.org/x/vuln/cmd/govulncheck@latest)"

tidy: ## Tidy go.mod
	go mod tidy

clean: ## Remove artifacts
	rm -f $(BINARY) $(BINARY).exe coverage.out
	rm -rf dist/
