# Quick Start Guide

Get your Clean Architecture API running in 5 minutes!

## Prerequisites

- Go 1.21+
- Docker & Docker Compose (or Podman)
- PostgreSQL (if running locally without Docker)

## Option 1: Docker Compose (Recommended)

```bash
# 1. Generate JWT secret
openssl rand -base64 32

# 2. Update .env file
nano .env
# Change JWT_SECRET to your generated value

# 3. Start everything
podman compose up -d

# 4. Check status
podman compose ps

# 5. View logs
podman compose logs -f app
```

**API is now running at:** `http://localhost:8080`

## Option 2: Local Development

```bash
# 1. Start PostgreSQL only
podman compose up -d postgres

# 2. Install dependencies
go mod download

# 3. Run the app
make run
# or: go run ./cmd/server
```

## Test the API

### 1. Register a User
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "admin123"
  }'
```

**Save the `access_token` from the response!**

### 3. Get Current User (Protected Route)
```bash
curl http://localhost:8080/api/auth/me \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN_HERE"
```

### 4. Get All Users (Admin Only)
```bash
curl http://localhost:8080/api/users \
  -H "Authorization: Bearer YOUR_ADMIN_ACCESS_TOKEN"
```

## API Endpoints

| Method | Endpoint | Auth | Role | Description |
|--------|----------|------|------|-------------|
| POST | `/api/auth/register` | ❌ | - | Register new user |
| POST | `/api/auth/login` | ❌ | - | Login and get JWT tokens |
| POST | `/api/auth/refresh` | ❌ | - | Refresh access token |
| GET | `/api/auth/me` | ✅ | Any | Get current user info |
| GET | `/api/users` | ✅ | Admin | Get all users |
| GET | `/api/users/{id}` | ✅ | Admin | Get user by ID |
| DELETE | `/api/users/{id}` | ✅ | Admin | Delete user |

## Common Commands

```bash
# Run locally
make run

# Build binary
make build

# Run tests
make test

# Format code
make fmt

# Generate JWT secret
make generate-jwt

# Start with Docker
make docker-up

# Stop Docker
make docker-down

# View logs
podman compose logs -f app
```

## Default Credentials

- **Email:** `admin@example.com`
- **Password:** `admin123`
- **Role:** `admin`

**⚠️ Change this in production!**

## Project Structure

```
go-energy-monitor/
├── cmd/server/main.go           # Entry point (DI container)
├── internal/
│   ├── domain/                  # Business entities
│   ├── repository/              # Data access (PORT + ADAPTER)
│   ├── service/                 # Business logic + JWT
│   ├── handler/                 # HTTP handlers
│   ├── middleware/              # JWT auth middleware
│   ├── dto/                     # Request/Response DTOs
│   └── util/                    # Utilities
├── pkg/
│   ├── database/                # DB connection
│   └── jwt/                     # JWT utilities
└── configs/                     # Configuration
```

## Troubleshooting

### "Connection refused"
Wait a few seconds for PostgreSQL to start:
```bash
podman compose logs postgres
```

### "Invalid JWT secret"
Make sure your `JWT_SECRET` in `.env` is at least 32 characters.

### "Port already in use"
Change `PORT` in `.env`:
```
PORT=3000
```

### Database errors
Reset everything:
```bash
podman compose down -v
podman compose up -d
```

## Next Steps

1. Read `README.md` for architecture details
2. Read `ARCHITECTURE.md` for deep dive
3. Add your energy monitoring features
4. Deploy to production

## JWT Token Flow

1. **Login** → Get `access_token` (15 min) + `refresh_token` (7 days)
2. **Use** → Add `Authorization: Bearer <access_token>` to headers
3. **Expired?** → Use `/api/auth/refresh` with `refresh_token`
4. **Refresh** → Get new `access_token`

## Environment Variables

```env
# Server
PORT=8080
ENV=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=energy_monitor

# JWT (CHANGE THIS!)
JWT_SECRET=your-super-secret-jwt-key-min-32-chars
```

---

Happy coding! 🚀
