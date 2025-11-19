# Energy Monitoring System - Clean Architecture + JWT

Production-ready REST API built with **Clean Architecture**, **JWT authentication**, PostgreSQL, and Go.

## 🏗️ Why This Architecture?

### ❌ Problems with the Old Flat Structure:
- All code in one package (main)
- Hard to test (tight coupling)
- Difficult to change database or add features
- No clear separation of concerns
- Business logic mixed with HTTP handling
- Session-based auth (doesn't scale horizontally)

### ✅ Clean Architecture Benefits:
- **Testable** - Each layer can be tested independently
- **Maintainable** - Clear boundaries, easy to understand
- **Scalable** - Easy to add features without breaking existing code
- **Flexible** - Swap database/framework without touching business logic
- **JWT** - Stateless, works with mobile apps, IoT devices, microservices

## 📐 Architecture Layers

```
┌─────────────────────────────────────────────────────────────┐
│                  Delivery Layer (HTTP)                       │
│  cmd/server/main.go → Handlers → DTOs → JSON Response       │
└────────────────────┬────────────────────────────────────────┘
                     │ Dependency Injection
┌────────────────────▼────────────────────────────────────────┐
│                  Service Layer                               │
│  Business Logic → Validation → JWT Token Generation         │
└────────────────────┬────────────────────────────────────────┘
                     │ Repository Interface (PORT)
┌────────────────────▼────────────────────────────────────────┐
│               Repository Layer (ADAPTER)                     │
│  PostgreSQL Implementation → SQL Queries                     │
└────────────────────┬────────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────────┐
│                  Database (PostgreSQL)                       │
└─────────────────────────────────────────────────────────────┘
```

### Layer Responsibilities:

**1. Domain Layer** (`internal/domain/`)
- Core business entities (`User`, `Device`, `Reading`)
- Business rules and validation
- Domain errors
- **NO dependencies** on other layers

**2. Repository Layer** (`internal/repository/`)
- **Interface** (port): Defines data access methods
- **Implementation** (adapter): PostgreSQL queries
- Abstracts database details from business logic

**3. Service Layer** (`internal/service/`)
- Business logic
- Orchestrates repositories
- JWT token generation/validation
- Transaction management

**4. Handler Layer** (`internal/handler/`)
- HTTP request/response handling
- Input validation
- DTO mapping
- HTTP status codes

**5. Middleware** (`internal/middleware/`)
- JWT authentication
- Authorization (role checking)
- Logging, CORS, etc.

## 🔑 JWT vs Sessions

| Feature | JWT (This Project) | Sessions (Old Way) |
|---------|-------------------|-------------------|
| **Scalability** | ✅ Stateless, works across servers | ❌ Needs shared session store |
| **Mobile Apps** | ✅ Perfect for mobile | ❌ Cookies don't work well |
| **IoT Devices** | ✅ Energy meters can authenticate | ❌ No cookie support |
| **Microservices** | ✅ Easy to verify tokens | ❌ Complex session sharing |
| **Performance** | ✅ No DB lookup per request | ❌ DB/Redis lookup each time |

## 🚀 Quick Start

### 1. Clone and Setup
```bash
cd go-energy-monitor
cp .env.example .env
# Edit .env and change JWT_SECRET
```

### 2. Start with Docker Compose
```bash
podman compose up -d
```

### 3. Or Run Locally
```bash
# Start PostgreSQL
podman compose up -d postgres

# Install dependencies
go mod download

# Run
make run
# or: go run ./cmd/server
```

## 📁 Project Structure

```
go-energy-monitor/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point (DI container)
├── internal/
│   ├── domain/                  # Business entities & rules
│   │   ├── user.go
│   │   └── errors.go
│   ├── repository/              # Data access layer
│   │   ├── user_repository.go           # Interface (PORT)
│   │   └── postgres_user_repository.go  # PostgreSQL adapter
│   ├── service/                 # Business logic
│   │   ├── auth_service.go      # Authentication logic + JWT
│   │   └── user_service.go      # User management logic
│   ├── handler/                 # HTTP handlers
│   │   ├── auth_handler.go      # /api/auth/* endpoints
│   │   └── user_handler.go      # /api/users/* endpoints
│   ├── middleware/              # HTTP middleware
│   │   └── auth.go              # JWT validation
│   ├── dto/                     # Data Transfer Objects
│   │   └── auth.go              # Request/Response structures
│   └── util/                    # Utilities
│       └── http.go              # JSON response helpers
├── pkg/                         # Reusable packages
│   ├── database/
│   │   └── postgres.go          # DB connection
│   └── jwt/
│       └── jwt.go               # JWT token utilities
├── configs/
│   └── config.go                # Configuration loading
├── Dockerfile
├── composeyml
├── go.mod
└── README.md
```

## 🔐 API Endpoints

### Public Endpoints

**Register:**
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

**Login:**
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin123"}'
```

Response:
```json
{
  "user": {
    "id": 1,
    "email": "admin@example.com",
    "role": "admin",
    "created_at": "2024-01-01T00:00:00Z"
  },
  "access_token": "eyJhbGc...",
  "refresh_token": "eyJhbGc...",
  "token_type": "Bearer",
  "expires_in": 900
}
```

**Refresh Token:**
```bash
curl -X POST http://localhost:8080/api/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"YOUR_REFRESH_TOKEN"}'
```

### Protected Endpoints (Require JWT)

**Get Current User:**
```bash
curl http://localhost:8080/api/auth/me \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

**Get All Users (Admin Only):**
```bash
curl http://localhost:8080/api/users \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN"
```

## 🧪 Testing the Architecture

The layered architecture makes testing easy:

**1. Test Domain Logic (No Dependencies):**
```go
func TestUser_Validate(t *testing.T) {
    user := &domain.User{Email: "", Password: "test"}
    err := user.Validate()
    assert.Equal(t, domain.ErrInvalidEmail, err)
}
```

**2. Test Service Layer (Mock Repository):**
```go
type MockUserRepo struct{}
func (m *MockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
    return &domain.User{ID: 1, Email: email}, nil
}

func TestAuthService_Login(t *testing.T) {
    mockRepo := &MockUserRepo{}
    service := service.NewAuthService(mockRepo, jwtUtil)
    // Test login logic
}
```

**3. Test Handlers (Mock Service):**
```go
func TestAuthHandler_Login(t *testing.T) {
    mockService := &MockAuthService{}
    handler := handler.NewAuthHandler(mockService)
    // Test HTTP handling
}
```

## 🔋 Adding Energy Monitoring Features

### 1. Add Domain Entities

`internal/domain/device.go`:
```go
type Device struct {
    ID       int
    Name     string
    UserID   int
    Location string
}
```

### 2. Create Repository Interface

`internal/repository/device_repository.go`:
```go
type DeviceRepository interface {
    Create(ctx context.Context, device *Device) error
    GetByUserID(ctx context.Context, userID int) ([]*Device, error)
}
```

### 3. Implement PostgreSQL Adapter

`internal/repository/postgres_device_repository.go`:
```go
type PostgresDeviceRepository struct {
    db *sql.DB
}
// Implement interface methods...
```

### 4. Create Service

`internal/service/device_service.go`:
```go
type DeviceService struct {
    deviceRepo repository.DeviceRepository
}
// Business logic here...
```

### 5. Add Handlers

`internal/handler/device_handler.go`:
```go
func (h *DeviceHandler) Create(w http.ResponseWriter, r *http.Request) {
    // Handle HTTP request
}
```

### 6. Wire Up in main.go

```go
deviceRepo := repository.NewPostgresDeviceRepository(db)
deviceService := service.NewDeviceService(deviceRepo)
deviceHandler := handler.NewDeviceHandler(deviceService)

r.Route("/api/devices", func(r chi.Router) {
    r.Use(authMiddleware.Authenticate)
    r.Post("/", deviceHandler.Create)
    r.Get("/", deviceHandler.GetAll)
})
```

## 🎯 Why This is Better

### Testability
```
Old Way: Test everything together (integration tests only)
New Way: Test each layer independently (unit + integration tests)
```

### Maintainability
```
Old Way: Change database? Touch every file
New Way: Change database? Only touch repository layer
```

### Scalability
```
Old Way: Sessions in memory/Redis, doesn't scale horizontally
New Way: Stateless JWT, scale infinitely
```

### Flexibility
```
Old Way: Stuck with Chi? Hard to change
New Way: Change HTTP framework? Only touch handlers
```

## 🚢 Production Checklist

- [ ] Change `JWT_SECRET` (use `make generate-jwt`)
- [ ] Set strong `DB_PASSWORD`
- [ ] Set `ENV=production`
- [ ] Enable HTTPS
- [ ] Add rate limiting
- [ ] Add request validation (use go-playground/validator)
- [ ] Add comprehensive logging
- [ ] Set up monitoring (Prometheus/Grafana)
- [ ] Add health checks for all dependencies
- [ ] Implement refresh token rotation
- [ ] Add password reset functionality

## 📚 Tech Stack

- **Go 1.21** - Language
- **Clean Architecture** - Design pattern
- **Chi v5** - HTTP router
- **JWT** - Authentication
- **PostgreSQL 16** - Database
- **Docker Compose** - Deployment

## 🤝 Contributing

This architecture is designed to be extended. Follow these principles:

1. **Domain layer** should have NO external dependencies
2. **Repository** should implement interfaces from domain
3. **Services** contain business logic, use repositories
4. **Handlers** only handle HTTP, delegate to services
5. **Use dependency injection** in main.go

## 📖 Resources

- [Clean Architecture by Uncle Bob](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [JWT Introduction](https://jwt.io/introduction)
- [Go Project Layout](https://github.com/golang-standards/project-layout)

---

Built with ❤️ using Clean Architecture principles
