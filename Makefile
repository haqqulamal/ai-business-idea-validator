.PHONY: help build run stop clean test docker-build docker-up docker-down install-deps

# Variables
DOCKER_COMPOSE := docker-compose
GO := go
BACKEND_DIR := ./backend
FRONTEND_DIR := ./frontend

help:
	@echo "AI Business Idea Validator - Available Commands"
	@echo "================================================"
	@echo "make build              - Build backend binary"
	@echo "make run                - Run backend locally"
	@echo "make test               - Run tests"
	@echo "make clean              - Clean build artifacts"
	@echo "make install-deps       - Install Go dependencies"
	@echo "make docker-build       - Build Docker images"
	@echo "make docker-up          - Start services with Docker Compose"
	@echo "make docker-down        - Stop services"
	@echo "make db-init            - Initialize database"
	@echo "make logs               - View Docker logs"
	@echo "make help               - Show this help message"

# Backend commands
build:
	@echo "Building backend..."
	cd $(BACKEND_DIR) && $(GO) build -o main .

run: install-deps
	@echo "Running backend..."
	cd $(BACKEND_DIR) && $(GO) run main.go

install-deps:
	@echo "Installing Go dependencies..."
	cd $(BACKEND_DIR) && $(GO) mod download

test:
	@echo "Running tests..."
	cd $(BACKEND_DIR) && $(GO) test ./...

clean:
	@echo "Cleaning..."
	rm -f $(BACKEND_DIR)/main
	rm -rf $(BACKEND_DIR)/bin/
	$(DOCKER_COMPOSE) down -v

# Docker commands
docker-build:
	@echo "Building Docker images..."
	$(DOCKER_COMPOSE) build

docker-up:
	@echo "Starting services with Docker Compose..."
	$(DOCKER_COMPOSE) up -d

docker-down:
	@echo "Stopping services..."
	$(DOCKER_COMPOSE) down

db-init:
	@echo "Initializing database..."
	docker-compose exec db psql -U postgres -d ai_validator -f /docker-entrypoint-initdb.d/schema.sql

logs:
	@echo "Showing Docker logs..."
	$(DOCKER_COMPOSE) logs -f

logs-backend:
	@echo "Showing backend logs..."
	$(DOCKER_COMPOSE) logs -f backend

logs-db:
	@echo "Showing database logs..."
	$(DOCKER_COMPOSE) logs -f db

# Development
dev: docker-up
	@echo "Development environment started"
	@echo "Frontend: http://localhost:3000"
	@echo "Backend: http://localhost:8080"
	@echo "Database: localhost:5432"

fmt:
	@echo "Formatting code..."
	cd $(BACKEND_DIR) && $(GO) fmt ./...

lint:
	@echo "Running linter..."
	cd $(BACKEND_DIR) && go vet ./...

# Quick start
quick-start: install-deps docker-build docker-up
	@echo "Quick start completed!"
	@echo "Services are running. Visit http://localhost:3000"
