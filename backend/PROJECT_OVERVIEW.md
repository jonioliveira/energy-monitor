# Project Overview

## 🏆 What Makes This Architecture Better?

### Comparison with Previous Flat Structure

| Aspect | Old (Flat) | New (Clean Architecture) |
|--------|-----------|-------------------------|
| **Structure** | Everything in main package | Layered by responsibility |
| **Testing** | Hard (everything coupled) | Easy (mock interfaces) |
| **Database** | SQLite hardcoded | Interface-based (any DB) |
| **Auth** | Session cookies | JWT tokens (stateless) |
| **Scalability** | Sessions need Redis | Stateless, scales infinitely |
| **Mobile/IoT** | Cookies don't work | JWT works everywhere |
| **Maintainability** | Change = touch everything | Change = single layer |
| **Business Logic** | Mixed with HTTP | Separated in services |

## 📦 Package Structure

```
go-energy-monitor/
│
├── 🚀 cmd/                          # Application Entry Points
│   └── server/
│       └── main.go                  # DI Container, wires everything together
│
├── 🔒 internal/                     # Private Application Code
│   │
│   ├── domain/                      # ⭐ CORE: Business Entities
│   │   ├── user.go                  # User entity + validation
│   │   └── errors.go                # Domain-specific errors
│   │
│   ├── repository/                  # 💾 DATA ACCESS LAYER
│   │   ├── user_repository.go       # Interface (PORT)
│   │   └── postgres_user_repository.go  # PostgreSQL implementation (ADAPTER)
│   │
│   ├── service/                     # 💼 BUSINESS LOGIC LAYER
│   │   ├── auth_service.go          # Authentication + JWT generation
│   │   └── user_service.go          # User management logic
│   │
│   ├── handler/                     # 🌐 PRESENTATION LAYER
│   │   ├── auth_handler.go          # HTTP handlers for /api/auth/*
│   │   └── user_handler.go          # HTTP handlers for /api/users/*
│   │
│   ├── middleware/                  # 🛡️ HTTP MIDDLEWARE
│   │   └── auth.go                  # JWT validation + role checking
│   │
│   ├── dto/                         # 📋 DATA TRANSFER OBJECTS
│   │   └── auth.go                  # Request/Response structures
│   │
│   └── util/                        # 🔧 UTILITIES
│       └── http.go                  # JSON response helpers
│
├── 📦 pkg/                          # Public Reusable Packages
│   ├── database/
│   │   └── postgres.go              # DB connection + pooling
│   └── jwt/
│       └── jwt.go                   # JWT token generation/validation
│
├── ⚙️ configs/
│   └── config.go                    # Configuration loading
│
├── 🐳 Docker/Deployment
│   ├── Dockerfile                   # Multi-stage build
│   ├── composeyml           # PostgreSQL + App
│   └── .env                         # Environment variables
│
├── 📚 Documentation
│   ├── README.md                    # Main documentation
│   ├── ARCHITECTURE.md              # Deep dive into design
│   ├── QUICKSTART.md                # 5-minute setup guide
│   └── PROJECT_OVERVIEW.md          # This file
│
└── 🔨 Build Tools
    ├── Makefile                     # Common commands
    ├── go.mod                       # Dependencies
    └── go.sum                       # Checksums
```

## 🎯 Key Design Decisions

### 1. Clean Architecture Layers

```
┌─────────────────────────────────────┐
│   Handlers (HTTP/Presentation)     │  ← Converts HTTP ↔ Domain
├─────────────────────────────────────┤
│   Services (Business Logic)        │  ← Core application logic
├─────────────────────────────────────┤
│   Repositories (Data Access)       │  ← Database operations
├─────────────────────────────────────┤
│   Domain (Entities)                │  ← Pure business objects
└─────────────────────────────────────┘
```

**Dependencies flow INWARD:**
- Handlers depend on Services
- Services depend on Repositories
- Repositories depend on Domain
- Domain depends on NOTHING

### 2. Repository Pattern (Ports & Adapters)

**Interface (Port):**
```go
type UserRepository interface {
    GetByEmail(ctx context.Context, email string) (*User, error)
}
```

**Implementation (Adapter):**
```go
type PostgresUserRepository struct { db *sql.DB }
type MongoUserRepository struct { client *mongo.Client }
type InMemoryUserRepository struct { users map[int]*User }
```

**Benefits:**
- Easy to swap databases
- Easy to test (mock the interface)
- Business logic doesn't know about SQL

### 3. JWT Authentication

**Access Token (short-lived, 15 minutes):**
```json
{
  "user_id": 1,
  "email": "user@example.com",
  "role": "admin",
  "exp": 1234567890
}
```

**Refresh Token (long-lived, 7 days):**
```json
{
  "user_id": 1,
  "exp": 1234567890
}
```

**Flow:**
1. Login → Get both tokens
2. Use access token for API calls
3. When expired → Use refresh token to get new access token
4. Repeat

### 4. Dependency Injection

**All dependencies injected in main.go:**
```go
// Create instances
userRepo := repository.NewPostgresUserRepository(db)
authService := service.NewAuthService(userRepo, jwtUtil)
authHandler := handler.NewAuthHandler(authService)

// Wire up routes
r.Post("/api/auth/login", authHandler.Login)
```

**Benefits:**
- Easy to test (inject mocks)
- Clear dependencies
- Flexible configuration

## 🔐 Security Features

1. **JWT Tokens** - Stateless authentication
2. **bcrypt** - Password hashing (cost 10)
3. **Role-Based Access** - Admin vs User
4. **SQL Injection Prevention** - Parameterized queries
5. **HTTP-Only** - Tokens in headers (not cookies)
6. **CORS** - Configurable cross-origin requests
7. **Context Timeouts** - Prevent long-running requests
8. **Health Checks** - Monitor application status

## 📊 API Examples

### Login and Get Token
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
    "role": "admin"
  },
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 900
}
```

### Use Token for Protected Route
```bash
curl http://localhost:8080/api/users \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."
```

## 🚀 Extending the System

### Add Energy Monitoring Features

**1. Add Domain Entity:**
```go
type Device struct {
    ID       int
    Name     string
    UserID   int
    Location string
}
```

**2. Create Repository Interface:**
```go
type DeviceRepository interface {
    Create(ctx context.Context, device *Device) error
    GetByUserID(ctx context.Context, userID int) ([]*Device, error)
}
```

**3. Implement Repository:**
```go
type PostgresDeviceRepository struct { db *sql.DB }
// Implement interface methods...
```

**4. Create Service:**
```go
type DeviceService struct {
    deviceRepo DeviceRepository
}
// Business logic here...
```

**5. Create Handler:**
```go
type DeviceHandler struct {
    deviceService *DeviceService
}
// HTTP handling here...
```

**6. Wire Up in main.go:**
```go
deviceRepo := repository.NewPostgresDeviceRepository(db)
deviceService := service.NewDeviceService(deviceRepo)
deviceHandler := handler.NewDeviceHandler(deviceService)

r.Post("/api/devices", deviceHandler.Create)
```

## 🧪 Testing Strategy

### Unit Tests (Fast, No Dependencies)
```go
// Test domain logic
func TestUser_Validate(t *testing.T) {
    user := &domain.User{Email: ""}
    err := user.Validate()
    assert.Equal(t, domain.ErrInvalidEmail, err)
}
```

### Integration Tests (With Mocks)
```go
// Test service with mocked repository
mockRepo := &MockUserRepository{}
mockRepo.On("GetByEmail", "test@test.com").Return(user, nil)

service := service.NewAuthService(mockRepo, jwtUtil)
token, _, err := service.Login(ctx, "test@test.com", "password")

assert.NoError(t, err)
mockRepo.AssertExpectations(t)
```

### E2E Tests (Full Stack)
```go
// Test entire API endpoint
server := setupTestServer()
req := httptest.NewRequest("POST", "/api/auth/login", body)
rr := httptest.NewRecorder()

server.ServeHTTP(rr, req)

assert.Equal(t, http.StatusOK, rr.Code)
```

## 📈 Performance Optimizations

1. **Connection Pooling** - Reuse database connections
2. **Context Timeouts** - Prevent slow queries
3. **JWT Claims** - Avoid DB lookups on every request
4. **Indexes** - Fast lookups on email, role
5. **Compression** - Gzip HTTP responses
6. **Health Checks** - Monitor service health

## 🎓 Learning Resources

- **Clean Architecture** - [Uncle Bob's Blog](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- **Hexagonal Architecture** - [Alistair Cockburn](https://alistair.cockburn.us/hexagonal-architecture/)
- **JWT** - [jwt.io](https://jwt.io/)
- **Go Best Practices** - [Effective Go](https://golang.org/doc/effective_go.html)

## 💡 Why This Matters for Energy Monitoring

1. **Scalability** - JWT = stateless, scale horizontally
2. **IoT Ready** - Energy meters can authenticate with JWT
3. **Mobile Apps** - JWT works on mobile, sessions don't
4. **Testability** - Mock repositories for unit tests
5. **Maintainability** - Clear separation of concerns
6. **Flexibility** - Swap PostgreSQL → TimescaleDB easily

---

This is production-ready architecture that will scale with your needs! 🚀
