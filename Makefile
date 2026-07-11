.PHONY: help build run test lint clean docker-up docker-down migrate swagger dev seed frontend-dev frontend-install github-achievements

APP_NAME=ticketforge
MAIN_PATH=./cmd/api
BINARY=bin/$(APP_NAME)
GOBIN ?= $(shell go env GOPATH)/bin
AIR ?= $(GOBIN)/air

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@mkdir -p bin
	go build -o $(BINARY) $(MAIN_PATH)

run: ## Run the application
	go run $(MAIN_PATH)

dev: ## Run with hot reload (Air)
	@test -x "$(AIR)" || (echo "Air not found. Run: make install-tools" && exit 1)
	"$(AIR)"

install-tools: ## Install development tools (Air, Swag)
	go install github.com/air-verse/air@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	@echo "Tools installed to $(GOBIN)"
	@echo "Ensure $(GOBIN) is in your PATH"

test: ## Run all tests
	go test ./... -v -race -coverprofile=coverage.out

test-unit: ## Run unit tests
	go test ./tests/unit/... -v

test-integration: ## Run integration tests
	go test ./tests/integration/... -v

lint: ## Run linter
	golangci-lint run ./...

clean: ## Clean build artifacts
	rm -rf bin/ tmp/ coverage.out coverage.html

docker-up: ## Start Docker services
	docker compose up -d

docker-down: ## Stop Docker services
	docker compose down

docker-build: ## Build Docker image
	docker compose build

migrate-up: ## Run database migrations
	goose -dir migrations postgres "host=localhost port=5432 user=ticketforge password=ticketforge dbname=ticketforge sslmode=disable" up

migrate-down: ## Rollback last migration
	goose -dir migrations postgres "host=localhost port=5432 user=ticketforge password=ticketforge dbname=ticketforge sslmode=disable" down

migrate-status: ## Show migration status
	goose -dir migrations postgres "host=localhost port=5432 user=ticketforge password=ticketforge dbname=ticketforge sslmode=disable" status

seed: ## Seed demo events and tickets
	go run ./cmd/seed

swagger: ## Generate Swagger docs
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

deps: ## Download dependencies
	go mod download
	go mod tidy

setup: deps docker-up ## Setup development environment
	@cp -n .env.example .env 2>/dev/null || true
	@mkdir -p uploads/avatars
	@echo "Development environment ready. Run 'make dev' to start."

frontend-install: ## Install frontend dependencies
	cd frontend && npm install

frontend-dev: ## Run frontend dev server
	cd frontend && npm run dev

frontend-build: ## Build frontend for production
	cd frontend && npm run build

dev-all: ## Run backend + frontend (requires two terminals or use concurrently)
	@echo "Run 'make dev' in one terminal and 'make frontend-dev' in another"

github-achievements: ## Run GitHub profile achievement automation (requires gh auth login)
	@chmod +x scripts/earn-github-achievements.sh
	@./scripts/earn-github-achievements.sh

.DEFAULT_GOAL := help
