# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Energy Monitor is a monorepo containing a full-stack energy monitoring application with:
- **Backend**: Go REST API using Clean Architecture with JWT authentication
- **Frontend**: Next.js 14 (App Router) with TypeScript and Tailwind CSS
- **Database**: PostgreSQL 16 with TimescaleDB extension for time-series energy metrics
- **IoT Integration**: Gateway agents that collect data from Shelly energy monitors

**For detailed architecture including IoT data collection, scalability, and Shelly device integration, see [ARCHITECTURE.md](ARCHITECTURE.md)**

## Common Commands

### Development
```bash
# Install all dependencies
make install

# Start all services with Docker Compose (recommended)
make up

# Start backend only (requires PostgreSQL running)
make dev-backend          # or: cd backend && go run ./cmd/server

# Start frontend only
make dev-frontend         # or: cd frontend && pnpm run dev

# View logs
make logs                 # All services
make logs-backend         # Backend only
make logs-frontend        # Frontend only

# Stop services
make down
```

### Building
```bash
# Build both backend and frontend
make build

# Build backend binary only
make build-backend        # or: cd backend && CGO_ENABLED=0 go build -o bin/server ./cmd/server

# Build frontend for production
make build-frontend       # or: cd frontend && pnpm run build
```

### Testing
```bash
# Run all tests
make test

# Run backend tests
make test-backend         # or: cd backend && go test -v ./...

# Run backend tests with coverage
cd backend && go test -cover ./...

# Run specific backend test
cd backend && go test -v ./internal/service/

# Run frontend tests
make test-frontend        # or: cd frontend && pnpm test
```

### Linting
```bash
# Lint both backend and frontend
make lint

# Lint backend only
cd backend && go fmt ./...

# Lint frontend only
cd frontend && pnpm run lint
```

### Utility
```bash
# Clean build artifacts
make clean

# Generate new JWT secret
openssl rand -base64 32
```

## Architecture

### Backend (Go - Clean Architecture)

The backend follows Clean Architecture with clear separation of concerns:

```
backend/
├── cmd/server/main.go              # Entry point - Dependency Injection container
├── internal/                       # Private application code
│   ├── domain/                     # Business entities (User, etc.) - NO external dependencies
│   ├── repository/                 # Data access interfaces + PostgreSQL implementations
│   ├── service/                    # Business logic + JWT token generation
│   ├── handler/                    # HTTP request handlers
│   ├── middleware/                 # JWT authentication, CORS, etc.
│   ├── dto/                        # Request/Response data structures
│   └── util/                       # HTTP response helpers
├── pkg/                            # Reusable packages
│   ├── database/                   # PostgreSQL connection + pooling
│   └── jwt/                        # JWT utilities
└── configs/                        # Configuration loading
```

**Dependency Rule**: Dependencies flow inward: `Handlers → Services → Repositories → Domain`

**Key Patterns**:
- **Repository Pattern**: Interfaces in `repository/`, PostgreSQL implementations in `postgres_*_repository.go`
- **Dependency Injection**: All dependencies wired up in `cmd/server/main.go`
- **JWT Authentication**: Stateless auth with access tokens (15 min) and refresh tokens (7 days)

**When adding new features**:
1. Define domain entity in `internal/domain/`
2. Create repository interface in `internal/repository/`
3. Implement PostgreSQL adapter in `internal/repository/postgres_*_repository.go`
4. Add business logic in `internal/service/`
5. Create DTOs in `internal/dto/`
6. Add HTTP handlers in `internal/handler/`
7. Wire up routes in `cmd/server/main.go`

### Frontend (Next.js 14)

```
frontend/
├── app/                            # Next.js 14 App Router
│   ├── page.tsx                    # Home page
│   ├── login/                      # Login page
│   ├── register/                   # Registration page
│   ├── dashboard/                  # Protected dashboard
│   └── admin/                      # Admin-only pages
├── components/                     # Reusable React components
├── lib/                            # API client, state management (Zustand)
└── types/                          # TypeScript type definitions
```

**Key Technologies**:
- Next.js 14 App Router
- TypeScript
- Tailwind CSS + DaisyUI
- Zustand for state management
- Axios for API calls
- react-hook-form for forms

**API Communication**:
- API client in `lib/api.ts` handles all backend communication
- JWT tokens stored in memory (Zustand store)
- Automatic token refresh on 401 responses

### Monorepo Structure

This is a monorepo with both backend and frontend in a single repository. Benefits:
- **Atomic changes**: Update API + UI in one commit
- **API contract sync**: Frontend and backend always in sync
- **Simplified development**: Single `git clone` to get started
- **Unified CI/CD**: Test and deploy both together

**Important**: Backend and frontend are independent services that communicate via REST API. Do not create imports between them - only communicate via HTTP.

## Environment Configuration

### Root `.env` (affects all services in Docker Compose)
```env
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=energy_monitor
JWT_SECRET=your-secret-key-change-this
BACKEND_PORT=8080
FRONTEND_PORT=3000
```

### Backend `.env` (backend-specific, optional override)
```env
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_SSLMODE=disable
ENV=development
```

### Frontend `.env.local`
```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

**Priority**: `backend/.env` overrides root `.env`

## Database

- **PostgreSQL 16** with connection pooling
- Managed via `composeyml`
- Connection details in `.env`
- Access: `localhost:5432`

## Authentication

JWT-based authentication (stateless, horizontally scalable):
- **Access tokens**: 15 minutes, contain user ID, email, and role
- **Refresh tokens**: 7 days, used to get new access tokens
- Middleware in `backend/internal/middleware/auth.go` validates JWT on protected routes
- Role-based authorization: `user` and `admin` roles

## Git Strategy

**Commit Convention**:
```
<type>(<scope>): <subject>

Examples:
feat(backend): add device CRUD endpoints
feat(frontend): add device management UI
fix(auth): resolve token refresh issue
```

**Types**: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`
**Scopes**: `backend`, `frontend`, `db`, `docker`, `ci`

**Atomic Commits**: When adding features that span backend + frontend, commit both together:
```bash
git add backend/ frontend/
git commit -m "feat: add device management

- Backend: device CRUD endpoints
- Frontend: device management UI"
```

## Testing Strategy

### Backend
- **Unit tests**: Test domain logic with no dependencies
- **Integration tests**: Test services with mocked repositories
- **E2E tests**: Test full HTTP endpoints with test database

Use table-driven tests for comprehensive coverage.

### Frontend
- Component tests with React Testing Library
- E2E tests with testing framework of choice

## Code Style

### Backend (Go)
- Follow Clean Architecture principles
- Domain layer must have NO external dependencies
- Use interfaces for repositories (Port/Adapter pattern)
- Inject dependencies via constructors
- Use context.Context for timeouts and cancellation
- Handle errors explicitly, return custom domain errors
- Use prepared statements to prevent SQL injection

### Frontend (TypeScript)
- Use TypeScript strictly (no `any`)
- Functional components with hooks
- Extract reusable logic to custom hooks
- Server components by default, add `'use client'` only when needed
- Colocate styles with components using Tailwind

## Security

- JWT tokens in Authorization header: `Bearer <token>`
- Passwords hashed with bcrypt (cost 10)
- Role-based access control in middleware
- SQL injection prevention via parameterized queries
- CORS configured in backend
- Change `JWT_SECRET` before production deployment

## Deployment

Services available at:
- **Backend**: http://localhost:8080
- **Frontend**: http://localhost:3000
- **Database**: localhost:5432

Health check: `curl http://localhost:8080/health`

## Troubleshooting

### Port already in use
```bash
lsof -ti:8080 | xargs kill -9    # Kill backend
lsof -ti:3000 | xargs kill -9    # Kill frontend
```

### Database connection issues
```bash
podman compose ps                 # Check if postgres is running
podman compose restart postgres   # Restart database
podman compose logs postgres      # View logs
```

### Frontend can't reach backend
- Verify backend is running: `curl http://localhost:8080/health`
- Check `frontend/.env.local` has `NEXT_PUBLIC_API_URL=http://localhost:8080`
- Ensure CORS is properly configured in backend

### Dependencies not found
```bash
make clean
make install
```
