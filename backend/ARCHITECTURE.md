# Architecture Deep Dive

## Clean Architecture Principles

### 1. Dependency Rule

**Dependencies point INWARD only:**

```
Domain ← Repository ← Service ← Handler
   ↑         ↑          ↑         ↑
   NO dependencies to outer layers
```

The domain layer knows NOTHING about:
- HTTP
- Databases
- JWT
- External libraries

### 2. Ports and Adapters (Hexagonal Architecture)

**Port** = Interface (what we need)
**Adapter** = Implementation (how we do it)

Example:
```go
// PORT (defined in repository layer)
type UserRepository interface {
    GetByEmail(ctx context.Context, email string) (*domain.User, error)
}

// ADAPTER (PostgreSQL implementation)
type PostgresUserRepository struct {
    db *sql.DB
}

func (r *PostgresUserRepository) GetByEmail(...) (*domain.User, error) {
    // SQL query here
}
```

**Benefits:**
- Easy to swap PostgreSQL → MongoDB → MySQL
- Easy to mock for testing
- Business logic doesn't care about database

### 3. Dependency Injection

**Bad (tight coupling):**
```go
func NewAuthService() *AuthService {
    db := sql.Open(...) // Creates its own dependencies
    repo := NewUserRepo(db)
    return &AuthService{repo: repo}
}
```

**Good (loose coupling):**
```go
func NewAuthService(repo UserRepository, jwt *JWTUtil) *AuthService {
    return &AuthService{
        repo: repo,  // Injected!
        jwt: jwt,    // Injected!
    }
}
```

**Benefits:**
- Easy to test (inject mocks)
- Flexible (inject different implementations)
- Clear dependencies

## JWT Authentication Flow

### 1. Registration/Login

```
Client                    API                    Database
  |                        |                         |
  |--- POST /auth/login -->|                         |
  |                        |--- GetByEmail(email) -->|
  |                        |<-- User ----------------|
  |                        |                         |
  |                        |-- Verify Password ------|
  |                        |                         |
  |                        |-- Generate JWT ---------|
  |                        |                         |
  |<-- {access_token} -----|                         |
  |                        |                         |
```

### 2. Authenticated Request

```
Client                    API                    Database
  |                        |                         |
  |--- GET /api/users ---->|                         |
  | Bearer: token          |                         |
  |                        |-- Validate JWT ---------|
  |                        |                         |
  |                        |-- Extract Claims -------|
  |                        |                         |
  |                        |--- GetByID(userID) ---->|
  |                        |<-- User ----------------|
  |                        |                         |
  |                        |-- Check Role ---------- |
  |                        |                         |
  |                        |--- GetAll() ----------->|
  |                        |<-- []User --------------|
  |                        |                         |
  |<-- JSON Response ------|                         |
```

### 3. Token Refresh

```
Client                    API
  |                        |
  |--- POST /auth/refresh ->|
  | refresh_token          |
  |                        |-- Validate Refresh Token
  |                        |
  |                        |-- Generate New Access Token
  |                        |
  |<-- {access_token} -----|
```

## Request Flow Through Layers

### Example: POST /api/auth/login

**1. HTTP Request arrives**
```
POST /api/auth/login
{
  "email": "user@example.com",
  "password": "password123"
}
```

**2. Router (main.go)**
```go
r.Post("/api/auth/login", authHandler.Login)
```

**3. Handler (auth_handler.go)**
```go
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    // Parse JSON request → DTO
    var req dto.LoginRequest
    json.Decode(r.Body, &req)
    
    // Delegate to service
    tokens, user, err := h.authService.Login(r.Context(), req.Email, req.Password)
    
    // Return JSON response
    json.Encode(w, dto.AuthResponse{...})
}
```

**4. Service (auth_service.go)**
```go
func (s *AuthService) Login(ctx context.Context, email, password string) (*TokenPair, *User, error) {
    // Get user from repository
    user, err := s.userRepo.GetByEmail(ctx, email)
    
    // Verify password
    if !bcrypt.Compare(user.Password, password) {
        return nil, domain.ErrInvalidCredentials
    }
    
    // Generate JWT tokens
    accessToken := s.jwtUtil.GenerateAccessToken(user.ID, user.Email, user.Role)
    refreshToken := s.jwtUtil.GenerateRefreshToken(user.ID)
    
    return &TokenPair{...}, user, nil
}
```

**5. Repository (postgres_user_repository.go)**
```go
func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
    // Execute SQL query
    query := "SELECT id, email, password, role FROM users WHERE email = $1"
    
    var user domain.User
    err := r.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Email, ...)
    
    return &user, nil
}
```

**6. Database**
```sql
SELECT id, email, password, role FROM users WHERE email = 'user@example.com';
```

## Adding New Features

### Example: Add Device Management

**Step 1: Domain Entity**
```go
// internal/domain/device.go
package domain

type Device struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    Type      string    `json:"type"`
    UserID    int       `json:"user_id"`
    Location  string    `json:"location"`
    CreatedAt time.Time `json:"created_at"`
}

func (d *Device) Validate() error {
    if d.Name == "" {
        return ErrInvalidName
    }
    return nil
}
```

**Step 2: Repository Interface**
```go
// internal/repository/device_repository.go
package repository

type DeviceRepository interface {
    Create(ctx context.Context, device *domain.Device) error
    GetByID(ctx context.Context, id int) (*domain.Device, error)
    GetByUserID(ctx context.Context, userID int) ([]*domain.Device, error)
    Update(ctx context.Context, device *domain.Device) error
    Delete(ctx context.Context, id int) error
}
```

**Step 3: PostgreSQL Implementation**
```go
// internal/repository/postgres_device_repository.go
package repository

type PostgresDeviceRepository struct {
    db *sql.DB
}

func NewPostgresDeviceRepository(db *sql.DB) DeviceRepository {
    return &PostgresDeviceRepository{db: db}
}

func (r *PostgresDeviceRepository) Create(ctx context.Context, device *domain.Device) error {
    query := `INSERT INTO devices (name, type, user_id, location) VALUES ($1, $2, $3, $4) RETURNING id`
    return r.db.QueryRowContext(ctx, query, device.Name, device.Type, device.UserID, device.Location).Scan(&device.ID)
}

// Implement other methods...
```

**Step 4: Service**
```go
// internal/service/device_service.go
package service

type DeviceService struct {
    deviceRepo repository.DeviceRepository
}

func NewDeviceService(deviceRepo repository.DeviceRepository) *DeviceService {
    return &DeviceService{deviceRepo: deviceRepo}
}

func (s *DeviceService) CreateDevice(ctx context.Context, device *domain.Device, userID int) error {
    // Validate
    if err := device.Validate(); err != nil {
        return err
    }
    
    // Set user ID
    device.UserID = userID
    
    // Save
    return s.deviceRepo.Create(ctx, device)
}

func (s *DeviceService) GetUserDevices(ctx context.Context, userID int) ([]*domain.Device, error) {
    return s.deviceRepo.GetByUserID(ctx, userID)
}
```

**Step 5: DTO**
```go
// internal/dto/device.go
package dto

type CreateDeviceRequest struct {
    Name     string `json:"name"`
    Type     string `json:"type"`
    Location string `json:"location"`
}

type DeviceResponse struct {
    ID        int    `json:"id"`
    Name      string `json:"name"`
    Type      string `json:"type"`
    Location  string `json:"location"`
    CreatedAt string `json:"created_at"`
}
```

**Step 6: Handler**
```go
// internal/handler/device_handler.go
package handler

type DeviceHandler struct {
    deviceService *service.DeviceService
}

func NewDeviceHandler(deviceService *service.DeviceService) *DeviceHandler {
    return &DeviceHandler{deviceService: deviceService}
}

func (h *DeviceHandler) Create(w http.ResponseWriter, r *http.Request) {
    // Get user from context
    user := middleware.GetUserFromContext(r.Context())
    
    // Parse request
    var req dto.CreateDeviceRequest
    json.NewDecoder(r.Body).Decode(&req)
    
    // Create device
    device := &domain.Device{
        Name:     req.Name,
        Type:     req.Type,
        Location: req.Location,
    }
    
    err := h.deviceService.CreateDevice(r.Context(), device, user.ID)
    if err != nil {
        util.RespondError(w, http.StatusBadRequest, err.Error())
        return
    }
    
    util.RespondJSON(w, http.StatusCreated, device)
}

func (h *DeviceHandler) GetAll(w http.ResponseWriter, r *http.Request) {
    user := middleware.GetUserFromContext(r.Context())
    
    devices, err := h.deviceService.GetUserDevices(r.Context(), user.ID)
    if err != nil {
        util.RespondError(w, http.StatusInternalServerError, "failed to get devices")
        return
    }
    
    util.RespondJSON(w, http.StatusOK, devices)
}
```

**Step 7: Wire Up in main.go**
```go
// Initialize repository
deviceRepo := repository.NewPostgresDeviceRepository(db)

// Initialize service
deviceService := service.NewDeviceService(deviceRepo)

// Initialize handler
deviceHandler := handler.NewDeviceHandler(deviceService)

// Add routes
r.Route("/api/devices", func(r chi.Router) {
    r.Use(authMiddleware.Authenticate)
    r.Post("/", deviceHandler.Create)
    r.Get("/", deviceHandler.GetAll)
})
```

## Testing Strategy

### Unit Tests (No Dependencies)

**Domain Tests:**
```go
func TestDevice_Validate(t *testing.T) {
    device := &domain.Device{Name: ""}
    err := device.Validate()
    assert.Error(t, err)
}
```

### Integration Tests (With Mocks)

**Service Tests:**
```go
type MockDeviceRepo struct {
    mock.Mock
}

func (m *MockDeviceRepo) Create(ctx context.Context, device *domain.Device) error {
    args := m.Called(ctx, device)
    return args.Error(0)
}

func TestDeviceService_CreateDevice(t *testing.T) {
    mockRepo := new(MockDeviceRepo)
    mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
    
    service := service.NewDeviceService(mockRepo)
    device := &domain.Device{Name: "Test"}
    
    err := service.CreateDevice(context.Background(), device, 1)
    
    assert.NoError(t, err)
    mockRepo.AssertExpectations(t)
}
```

### E2E Tests (Full Stack)

```go
func TestDeviceAPI_Create(t *testing.T) {
    // Setup test database
    db := setupTestDB()
    defer db.Close()
    
    // Setup server
    server := setupTestServer(db)
    
    // Login to get token
    token := login(t, server, "user@test.com", "password")
    
    // Create device
    req := httptest.NewRequest("POST", "/api/devices", strings.NewReader(`{"name":"Device1"}`))
    req.Header.Set("Authorization", "Bearer "+token)
    
    rr := httptest.NewRecorder()
    server.ServeHTTP(rr, req)
    
    assert.Equal(t, http.StatusCreated, rr.Code)
}
```

## Performance Considerations

### 1. Connection Pooling
```go
db.SetMaxOpenConns(25)      // Max connections
db.SetMaxIdleConns(5)       // Keep 5 ready
db.SetConnMaxLifetime(5m)   // Recycle connections
```

### 2. Context Timeouts
```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
```

### 3. JWT Claims Caching
Instead of DB lookup on every request, JWT contains user info:
```go
type Claims struct {
    UserID int
    Email  string
    Role   string  // No DB lookup needed for authorization!
}
```

## Security Best Practices

1. **Never log passwords or tokens**
2. **Use HTTPS in production**
3. **Rotate JWT secrets regularly**
4. **Implement refresh token rotation**
5. **Add rate limiting**
6. **Validate all inputs**
7. **Use prepared statements (parameterized queries)**
8. **Set secure HTTP headers**

---

This architecture is production-ready and designed for growth!
