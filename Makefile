# Distributed Trading Platform — Makefile
# Usage: make <target>

.PHONY: help install test lint vet staticcheck security build docker clean mod-tidy

help:
	@echo "Distributed Trading Platform - Development Commands"
	@echo ""
	@echo "Setup:"
	@echo "  install        Download and verify dependencies"
	@echo "  mod-tidy       Run go mod tidy and verify"
	@echo ""
	@echo "Quality:"
	@echo "  lint           Run golangci-lint"
	@echo "  vet            Run go vet"
	@echo "  staticcheck    Run staticcheck"
	@echo "  security       Run security scans (gosec, govulncheck)"
	@echo "  check-all      Run all quality checks"
	@echo ""
	@echo "Testing:"
	@echo "  test           Run go test with race detector and coverage"
	@echo "  test-verbose   Run tests with verbose output"
	@echo ""
	@echo "Build:"
	@echo "  build          Build binary (CGO_ENABLED=0)"
	@echo "  docker         Build Docker image"
	@echo "  docker-test    Test Docker container"
	@echo ""
	@echo "Run:"
	@echo "  run            Run single node (requires .env)"
	@echo "  run-cluster    Run 3-node cluster via docker-compose"
	@echo ""
	@echo "Maintenance:"
	@echo "  clean          Remove build artifacts and cache"
	@echo "  update-deps    Update dependencies to latest compatible versions"

# ─── Setup ────────────────────────────────────────────────────────────────
install:
	go mod download
	go mod verify

mod-tidy:
	go mod tidy
	go mod verify

# ─── Quality ──────────────────────────────────────────────────────────────
lint:
	golangci-lint run --timeout=5m

vet:
	go vet ./...

staticcheck:
	go install honnef.co/go/tools/cmd/staticcheck@latest
	staticcheck ./...

security:
	go install github.com/securego/gosec/v2/cmd/gosec@latest
	gosec ./...
	go install golang.org/x/vuln/cmd/govulncheck@latest
	govulncheck ./...

check-all: lint vet staticcheck security test

# ─── Testing ──────────────────────────────────────────────────────────────
test:
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...

test-verbose:
	go test -v -race -count=1 ./...

# ─── Build ────────────────────────────────────────────────────────────────
build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o trading-platform .

docker:
	docker build -t distributed-trading-platform .

docker-test:
	docker run --rm distributed-trading-platform --help

# ─── Run ──────────────────────────────────────────────────────────────────
run:
	@if [ ! -f .env ]; then echo "Error: .env file not found. Copy .env.example to .env and configure."; exit 1; fi
	./trading-platform

run-cluster:
	docker-compose up --build

# ─── Maintenance ──────────────────────────────────────────────────────────
clean:
	rm -f trading-platform coverage.out
	docker-compose down -v 2>/dev/null || true
	go clean -cache -modcache -testcache

update-deps:
	go get -u ./...
	go mod tidy