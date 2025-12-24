.PHONY: help run test lint migrate-up migrate-down migrate-create swagger docker-up docker-down clean build

# Variables
APP_NAME=salebuddy
API_BINARY=bin/api
WORKER_BINARY=bin/worker
MIGRATE_BINARY=bin/migrate

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install dependencies
	go mod download
	go mod tidy

build: ## Build all binaries
	@echo "Building API server..."
	@mkdir -p bin
	go build -o $(API_BINARY) ./cmd/api
	@echo "Building worker..."
	go build -o $(WORKER_BINARY) ./cmd/worker
	@echo "Build complete!"

run-api: ## Run API server
	go run ./cmd/api/main.go

run-worker: ## Run background worker
	go run ./cmd/worker/main.go

run: ## Run both API and worker (requires separate terminals)
	@echo "Run 'make run-api' in one terminal and 'make run-worker' in another"

test: ## Run tests
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

test-coverage: test ## Run tests with coverage report
	go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint: ## Run linter
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

fmt: ## Format code
	go fmt ./...
	goimports -w .

migrate-up: ## Run database migrations up
	@which migrate > /dev/null || (echo "Installing migrate..." && go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest)
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down: ## Rollback database migrations
	@which migrate > /dev/null || (echo "Installing migrate..." && go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest)
	migrate -path migrations -database "$(DATABASE_URL)" down

migrate-create: ## Create a new migration file (usage: make migrate-create name=create_users_table)
	@which migrate > /dev/null || (echo "Installing migrate..." && go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest)
	@test -n "$(name)" || (echo "Error: name is required. Usage: make migrate-create name=your_migration_name" && exit 1)
	migrate create -ext sql -dir migrations -seq $(name)

swagger: ## Generate Swagger documentation
	@which swag > /dev/null || (echo "Installing swag..." && go install github.com/swaggo/swag/cmd/swag@latest)
	swag init -g cmd/api/main.go -o docs

docker-up: ## Start all services with docker-compose
	docker-compose up -d

docker-down: ## Stop all services
	docker-compose down

docker-logs: ## Show docker logs
	docker-compose logs -f

docker-rebuild: ## Rebuild and restart docker containers
	docker-compose down
	docker-compose up -d --build

clean: ## Clean build artifacts
	rm -rf bin/
	rm -rf docs/
	rm -f coverage.txt coverage.html

dev-setup: install swagger ## Setup development environment
	@echo "Creating .env file from .env.example if it doesn't exist..."
	@test -f .env || cp .env.example .env
	@echo "Development setup complete!"
	@echo "Run 'make docker-up' to start services"

.DEFAULT_GOAL := help
