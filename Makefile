.PHONY: help dev dev-backend dev-frontend install build up down logs clean test

help:
	@echo "Energy Monitor - Monorepo Commands"
	@echo ""
	@echo "Development:"
	@echo "  make dev              - Start both backend and frontend in dev mode"
	@echo "  make dev-backend      - Start only backend (Go)"
	@echo "  make dev-frontend     - Start only frontend (Next.js)"
	@echo "  make install          - Install all dependencies"
	@echo ""
	@echo "Docker:"
	@echo "  make up               - Start all services with Docker Compose"
	@echo "  make down             - Stop all services"
	@echo "  make logs             - View logs from all services"
	@echo "  make logs-backend     - View backend logs"
	@echo "  make logs-frontend    - View frontend logs"
	@echo ""
	@echo "Build:"
	@echo "  make build            - Build both backend and frontend"
	@echo "  make build-backend    - Build backend binary"
	@echo "  make build-frontend   - Build frontend for production"
	@echo ""
	@echo "Testing:"
	@echo "  make test             - Run all tests"
	@echo "  make test-backend     - Run backend tests"
	@echo "  make test-frontend    - Run frontend tests"
	@echo ""
	@echo "Utility:"
	@echo "  make clean            - Clean build artifacts"
	@echo "  make lint             - Run linters"

install:
	@echo "Installing backend dependencies..."
	cd backend && go mod download
	@echo "Installing frontend dependencies..."
	cd frontend && pnpm install
	@echo "✅ Dependencies installed!"

dev-backend:
	@echo "Starting backend..."
	cd backend && go run ./cmd/server

dev-frontend:
	@echo "Starting frontend..."
	cd frontend && pnpm run dev

dev:
	@echo "Starting backend and frontend..."
	@echo "Run 'make dev-backend' and 'make dev-frontend' in separate terminals"

up:
	@echo "Starting all services with Docker Compose..."
	podman compose up -d
	@echo "✅ Services started!"
	@echo "Backend: http://localhost:8080"
	@echo "Frontend: http://localhost:3000"
	@echo "Database: localhost:5432"

down:
	@echo "Stopping services..."
	podman compose down

logs:
	podman compose logs -f

logs-backend:
	podman compose logs -f backend

logs-frontend:
	podman compose logs -f frontend

build:
	@echo "Building backend..."
	cd backend && CGO_ENABLED=0 go build -o bin/server ./cmd/server
	@echo "Building frontend..."
	cd frontend && pnpm run build
	@echo "✅ Build complete!"

build-backend:
	@echo "Building backend..."
	cd backend && CGO_ENABLED=0 go build -o bin/server ./cmd/server

build-frontend:
	@echo "Building frontend..."
	cd frontend && pnpm run build

test:
	@echo "Running backend tests..."
	cd backend && go test -v ./...
	@echo "Running frontend tests..."
	cd frontend && pnpm test

test-backend:
	cd backend && go test -v ./...

test-frontend:
	cd frontend && pnpm test

lint:
	@echo "Linting backend..."
	cd backend && go fmt ./...
	@echo "Linting frontend..."
	cd frontend && pnpm run lint

clean:
	@echo "Cleaning backend..."
	cd backend && rm -rf bin/ vendor/
	@echo "Cleaning frontend..."
	cd frontend && rm -rf .next/ out/ node_modules/
	@echo "✅ Clean complete!"
