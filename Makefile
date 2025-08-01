# Imperial Fleet API Makefile

# Variables
APP_NAME=imperial-fleet-api
DOCKER_IMAGE=imperial-fleet-api
DOCKER_TAG=latest
GO_VERSION=1.24

# Colors for output
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
NC=\033[0m # No Color

.PHONY: help build run test clean docker-build docker-run docker-stop docker-clean ssl-generate

# Default target
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development Commands
build: ## Build the application
	@echo "$(YELLOW)Building $(APP_NAME)...$(NC)"
	@CGO_ENABLED=1 go build -o bin/$(APP_NAME) cmd/server/main.go
	@echo "$(GREEN)Build completed!$(NC)"

run: ## Run the application (starts the database if necessary)
	@echo "$(YELLOW)Starting services...$(NC)"
	@docker-compose up -d postgres  # Inicia o banco de dados
	@echo "$(YELLOW)Running $(APP_NAME)...$(NC)"
	@go run cmd/server/main.go

dev: ## Run the application in development mode with hot reload
	@echo "$(YELLOW)Starting development server...$(NC)"
	@air -c .air.toml

# Testing Commands
test: ## Run all tests
	@echo "$(YELLOW)Running all tests...$(NC)"
	@CGO_ENABLED=1 go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Tests completed! Coverage report: coverage.html$(NC)"

test-unit: ## Run unit tests only
	@echo "$(YELLOW)Running unit tests...$(NC)"
	@CGO_ENABLED=1 go test -v -race -short ./test/unit/...

test-integration: ## Run integration tests only
	@echo "$(YELLOW)Running integration tests...$(NC)"
	@CGO_ENABLED=1 go test -v -race ./test/integration/...

test-coverage: ## Generate test coverage report
	@echo "$(YELLOW)Generating coverage report...$(NC)"
	@CGO_ENABLED=1 go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@go tool cover -func=coverage.out | tail -1
	@echo "$(GREEN)Coverage report generated: coverage.html$(NC)"

benchmark: ## Run benchmark tests
	@echo "$(YELLOW)Running benchmarks...$(NC)"
	@CGO_ENABLED=1 go test -bench=. -benchmem ./test/unit/...

# Code Quality Commands
lint: ## Run linter
	@echo "$(YELLOW)Running linter...$(NC)"
	@golangci-lint run ./...
	@echo "$(GREEN)Linting completed!$(NC)"

format: ## Format code
	@echo "$(YELLOW)Formatting code...$(NC)"
	@go fmt ./...
	@echo "$(GREEN)Code formatted!$(NC)"

vet: ## Run go vet
	@echo "$(YELLOW)Running go vet...$(NC)"
	@go vet ./...
	@echo "$(GREEN)Vet completed!$(NC)"

# Dependency Management
deps: ## Download dependencies
	@echo "$(YELLOW)Downloading dependencies...$(NC)"
	@go mod download
	@echo "$(GREEN)Dependencies downloaded!$(NC)"

tidy: ## Tidy dependencies
	@echo "$(YELLOW)Tidying dependencies...$(NC)"
	@go mod tidy
	@echo "$(GREEN)Dependencies tidied!$(NC)"

# Docker Commands
docker-build: ## Build Docker image
	@echo "$(YELLOW)Building Docker image...$(NC)"
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "$(GREEN)Docker image built!$(NC)"

docker-run: ## Run application with Docker Compose
	@echo "$(YELLOW)Starting services with Docker Compose...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)Services started!$(NC)"

docker-dev: ## Run development environment
	@echo "$(YELLOW)Starting development environment...$(NC)"
	@docker-compose -f docker-compose.dev.yml up -d
	@echo "$(GREEN)Development environment started!$(NC)"

docker-stop: ## Stop Docker containers
	@echo "$(YELLOW)Stopping Docker containers...$(NC)"
	@docker-compose down
	@echo "$(GREEN)Containers stopped!$(NC)"

docker-stop-dev: ## Stop development containers
	@echo "$(YELLOW)Stopping development containers...$(NC)"
	@docker-compose -f docker-compose.dev.yml down
	@echo "$(GREEN)Development containers stopped!$(NC)"

docker-clean: ## Clean Docker containers and volumes
	@echo "$(YELLOW)Cleaning Docker artifacts...$(NC)"
	@docker-compose down -v --remove-orphans
	@docker system prune -f
	@echo "$(GREEN)Docker cleanup completed!$(NC)"

docker-logs: ## Show Docker logs
	@docker-compose logs -f

docker-logs-api: ## Show API logs
	@docker-compose logs -f api

# SSL certificates
ssl-generate: ## Generate SSL certificates
	@echo "$(YELLOW)Generating SSL certificates...$(NC)"
	@./scripts/generate-ssl.sh
	@echo "$(GREEN)SSL certificates generated!$(NC)"

# Cleanup Commands
clean: ## Clean build artifacts
	@echo "$(YELLOW)Cleaning build artifacts...$(NC)"
	@rm -rf bin/
	@rm -rf coverage.out coverage.html
	@rm -rf tmp/
	@go clean -cache -testcache
	@echo "$(GREEN)Cleanup completed!$(NC)"

# Installation Commands
install-tools: ## Install development tools
	@echo "$(YELLOW)Installing development tools...$(NC)"
	@go install github.com/air-verse/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "$(GREEN)Development tools installed!$(NC)"

# Environment Commands
env-setup: ## Setup environment file
	@echo "$(YELLOW)Setting up environment file...$(NC)"
	@cp .env.example .env
	@echo "$(GREEN)Environment file created! Please update .env with your settings.$(NC)"

setup: install-tools deps env-setup ## Setup development environment
	@echo "$(GREEN)Development environment setup completed!$(NC)"
	@echo "$(BLUE)Next steps:$(NC)"
	@echo "1. Update .env file with your database credentials"
	@echo "2. Run 'make ssl-generate' to create SSL certificates"
	@echo "3. Run 'make docker-run' to start all services"
	@echo "4. Access the API at https://localhost"
