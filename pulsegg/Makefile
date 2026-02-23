.PHONY: help dev stop build test deps generate migrate-up migrate-down clean dashboard

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

dev: ## Start all services with Docker Compose
	@if [ ! -f .env ]; then cp .env.example .env && echo "Created .env — add your GEMINI_API_KEY"; fi
	docker compose up --build

stop: ## Stop all services
	docker compose down

build: ## Build all Go binaries locally
	go build -o bin/pulse-api      ./cmd/pulse-api
	go build -o bin/match-ingestor ./cmd/match-ingestor
	go build -o bin/ai-pipeline    ./cmd/ai-pipeline

test: ## Run all tests
	go test ./... -v -race -count=1

deps: ## Install all dependencies
	go mod tidy
	cd dashboard && npm install

generate: ## Run gqlgen code generation
	go run github.com/99designs/gqlgen@latest generate

migrate-up: ## Run database migrations
	docker compose exec -T postgres psql -U pulsegg -d pulsegg < migrations/000001_init.up.sql

migrate-down: ## Rollback migrations
	docker compose exec -T postgres psql -U pulsegg -d pulsegg < migrations/000001_init.down.sql

dashboard: ## Start Next.js dashboard
	cd dashboard && npm install && npm run dev

clean: ## Clean build artifacts
	rm -rf bin/ dashboard/.next/ dashboard/node_modules/ dashboard/generated/
