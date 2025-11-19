.PHONY: help run build test clean dev docker-up docker-down migrate

help:
	@echo "Available commands:"
	@echo "  make run          - Run the application"
	@echo "  make build        - Build the binary"
	@echo "  make test         - Run tests"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make dev          - Run with auto-reload"
	@echo "  make docker-up    - Start with Docker Compose"
	@echo "  make docker-down  - Stop Docker Compose"
	@echo "  make migrate      - Run database migrations"

run:
	@echo "Starting application..."
	go run ./cmd/server

build:
	@echo "Building..."
	CGO_ENABLED=0 go build -o bin/server ./cmd/server

test:
	@echo "Running tests..."
	go test -v -cover ./...

clean:
	@echo "Cleaning..."
	rm -rf bin/
	go clean

dev:
	@echo "Starting with hot reload (requires air)..."
	@command -v air >/dev/null 2>&1 || { echo "Installing air..."; go install github.com/cosmtrek/air@latest; }
	air

docker-up:
	@echo "Starting with Docker Compose..."
	podman compose up -d
	@echo "✅ Services started!"
	@echo "🌐 API: http://localhost:8080"

docker-down:
	@echo "Stopping services..."
	podman compose down

migrate:
	@echo "Running migrations..."
	@psql -h localhost -p 5432 -U postgres -d energy_monitor -f db/migrations/001_init.sql

lint:
	@echo "Running linter..."
	golangci-lint run

fmt:
	@echo "Formatting code..."
	go fmt ./...

generate-jwt:
	@echo "Generated JWT secret:"
	@openssl rand -base64 32
