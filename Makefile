.PHONY: help setup start stop reset simulate test clean

help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

setup: ## Setup the development environment
	@echo "Setting up development environment..."
	docker-compose up -d postgres
	@echo "Waiting for database to be ready..."
	@sleep 5
	cd tooling && go run main.go resetdb
	@echo "Setup complete!"

start: ## Start all services
	@echo "Starting services..."
	@echo "Starting Dona service on port 9000..."
	@cd openapi-dona && go run main.go &
	@echo "Starting Koperasi service on port 8000..."
	@cd service-koperasi && go run main.go &
	@echo "Services started. Use 'make stop' to stop them."

stop: ## Stop all services
	@echo "Stopping services..."
	@pkill -f "go run main.go" || true
	@echo "Services stopped."

reset: ## Reset database schema
	@echo "Resetting database..."
	cd tooling && go run main.go resetdb

simulate: ## Run simulation (usage: make simulate COUNT=10)
	@echo "Running simulation with $(or $(COUNT),10) members..."
	cd tooling && go run main.go simulate $(or $(COUNT),10)

test: ## Run tests
	@echo "Running tests..."
	@cd openapi-dona && go test ./...
	@cd service-koperasi && go test ./...

clean: ## Clean up
	@echo "Cleaning up..."
	docker-compose down -v
	@echo "Cleanup complete."

deps: ## Install dependencies
	@echo "Installing dependencies..."
	go mod tidy
	@echo "Dependencies installed."
