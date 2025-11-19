# Complete Setup Guide

Get both backend and frontend running together!

## 🎯 Prerequisites

- Node.js 20+ and npm
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL (if not using Docker)

## 🚀 Quick Start (Both Services)

### Option 1: Docker Compose (Recommended)

```bash
# 1. Start Backend (Go API + PostgreSQL)
cd go-energy-monitor
podman compose up -d

# 2. Start Frontend (Next.js)
cd ../energy-monitor-frontend
npm install
npm run dev
```

✅ **Backend:** http://localhost:8080  
✅ **Frontend:** http://localhost:3000

### Option 2: Manual Setup

**Terminal 1 - Backend:**
```bash
cd go-energy-monitor
podman compose up -d postgres
go run ./cmd/server
```

**Terminal 2 - Frontend:**
```bash
cd energy-monitor-frontend
npm install
npm run dev
```

## 🔄 Complete Architecture

```
┌─────────────────────────────────────────────────────┐
│          Browser (http://localhost:3000)            │
│                                                      │
│  Next.js Frontend (React + Tailwind + DaisyUI)     │
└────────────────┬────────────────────────────────────┘
                 │
                 │ HTTP + JWT
                 │
┌────────────────▼────────────────────────────────────┐
│          Go API (http://localhost:8080)             │
│                                                      │
│  ┌────────────────────────────────────────────┐    │
│  │  Clean Architecture Layers                 │    │
│  │  - Handlers (HTTP)                         │    │
│  │  - Services (Business Logic + JWT)         │    │
│  │  - Repositories (Data Access)              │    │
│  │  - Domain (Entities)                       │    │
│  └────────────────────────────────────────────┘    │
└────────────────┬────────────────────────────────────┘
                 │
                 │ PostgreSQL Protocol
                 │
┌────────────────▼────────────────────────────────────┐
│          PostgreSQL (localhost:5432)                │
│                                                      │
│  Database: energy_monitor                           │
│  Tables: users                                       │
└─────────────────────────────────────────────────────┘
```

## 📝 Step-by-Step Setup

### 1. Setup Backend

```bash
cd go-energy-monitor

# Configure environment
cp .env.example .env
nano .env  # Edit JWT_SECRET

# Start database
podman compose up -d postgres

# Run migrations (automatic on start)
go run ./cmd/server
```

**Verify backend:**
```bash
curl http://localhost:8080/health
# Should return: {"status":"ok"}
```

### 2. Setup Frontend

```bash
cd energy-monitor-frontend

# Install dependencies
npm install

# Configure environment
cp .env.local.example .env.local
# Edit if needed (default is http://localhost:8080)

# Start development server
npm run dev
```

**Verify frontend:**
Open http://localhost:3000

### 3. Test Authentication

**Login:**
1. Go to http://localhost:3000/login
2. Use demo credentials:
   - Email: `admin@example.com`
   - Password: `admin123`
3. You'll be redirected to `/dashboard`

**Register:**
1. Go to http://localhost:3000/register
2. Create new account
3. Auto-login after registration

## 🔐 Authentication Flow

### 1. User Logs In

```
Frontend                API                   Database
   |                     |                       |
   |--- POST /login ---->|                       |
   |   {email,password}  |                       |
   |                     |--- Query user ------->|
   |                     |<-- User data ---------|
   |                     |                       |
   |                     |-- Verify password     |
   |                     |-- Generate JWT        |
   |                     |                       |
   |<-- {tokens,user} ---|                       |
   |                     |                       |
```

### 2. Making Authenticated Requests

```
Frontend                API
   |                     |
   |--- GET /users ----->|
   | Bearer: jwt_token   |
   |                     |-- Validate JWT
   |                     |-- Extract user_id
   |                     |-- Check permissions
   |                     |
   |<-- JSON data -------|
```

### 3. Token Refresh (Automatic)

```
Frontend                API
   |                     |
   |--- GET /users ----->|
   | Bearer: expired     |
   |                     |
   |<-- 401 Error -------|
   |                     |
   |--- POST /refresh -->|
   | refresh_token       |
   |                     |
   |<-- new tokens ------|
   |                     |
   |--- Retry request -->|
   | Bearer: new_token   |
   |                     |
   |<-- Success data ----|
```

## 🎨 Using the Application

### As Regular User

1. **Register/Login** → Access granted
2. **Dashboard** → View your stats
3. **Profile** → Manage account
4. **Devices** → (Coming soon)

### As Admin

1. **Login** with admin credentials
2. **Dashboard** → View overview
3. **Admin Panel** → Manage all users
4. **Delete users** → Remove accounts
5. **View system stats**

## 🔧 Environment Variables

### Backend (`.env`)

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
DB_SSLMODE=disable

# JWT (CHANGE THIS!)
JWT_SECRET=your-super-secret-jwt-key-min-32-chars
```

### Frontend (`.env.local`)

```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

## 🐳 Docker Deployment

### All Services with Docker Compose

Create `podman compose-full.yml`:

```yaml
version: '3.8'

services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: energy_monitor
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    networks:
      - app-network

  backend:
    build: ./go-energy-monitor
    ports:
      - "8080:8080"
    environment:
      - DB_HOST=postgres
      - DB_PORT=5432
      - JWT_SECRET=your-secret-key
    depends_on:
      - postgres
    networks:
      - app-network

  frontend:
    build: ./energy-monitor-frontend
    ports:
      - "3000:3000"
    environment:
      - NEXT_PUBLIC_API_URL=http://localhost:8080
    depends_on:
      - backend
    networks:
      - app-network

volumes:
  postgres_data:

networks:
  app-network:
    driver: bridge
```

Run everything:
```bash
podman compose -f podman compose-full.yml up -d
```

## 📊 API Endpoints

| Method | Endpoint | Auth | Role | Frontend Page |
|--------|----------|------|------|---------------|
| POST | `/api/auth/register` | ❌ | - | `/register` |
| POST | `/api/auth/login` | ❌ | - | `/login` |
| POST | `/api/auth/refresh` | ❌ | - | Auto |
| GET | `/api/auth/me` | ✅ | Any | `/dashboard` |
| GET | `/api/users` | ✅ | Admin | `/admin` |
| DELETE | `/api/users/{id}` | ✅ | Admin | `/admin` |

## 🧪 Testing the Integration

### 1. Test Backend Health
```bash
curl http://localhost:8080/health
```

### 2. Test Registration
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

### 3. Test Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin123"}'
```

Save the `access_token` from response!

### 4. Test Protected Route
```bash
curl http://localhost:8080/api/users \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

## 🐛 Troubleshooting

### Backend won't start

```bash
# Check PostgreSQL
podman compose logs postgres

# Reset database
podman compose down -v
podman compose up -d
```

### Frontend can't connect to API

1. Check backend is running: `http://localhost:8080/health`
2. Check `.env.local` has correct `NEXT_PUBLIC_API_URL`
3. Check CORS in backend (already configured)

### Token issues

```bash
# Generate new JWT secret
openssl rand -base64 32

# Update .env in backend
JWT_SECRET=new_generated_secret

# Restart backend
```

### Port conflicts

```bash
# Backend using 8080
lsof -i :8080
kill -9 <PID>

# Frontend using 3000
lsof -i :3000
kill -9 <PID>
```

## 🎯 What's Included

### Backend (Go)
✅ Clean Architecture
✅ JWT Authentication (access + refresh tokens)
✅ Role-based Authorization
✅ PostgreSQL with migrations
✅ Connection pooling
✅ Health checks
✅ Comprehensive documentation

### Frontend (Next.js)
✅ Next.js 14 with App Router
✅ TypeScript
✅ Tailwind CSS + DaisyUI
✅ Automatic token refresh
✅ Protected routes
✅ Form validation
✅ Responsive design
✅ Admin panel

## 🚀 Production Deployment

### Backend
1. Change `JWT_SECRET` to secure random value
2. Set `ENV=production`
3. Use strong `DB_PASSWORD`
4. Enable HTTPS
5. Add rate limiting
6. Set up monitoring

### Frontend
1. Build: `npm run build`
2. Set production API URL
3. Deploy to Vercel/Netlify/Docker
4. Configure CDN
5. Enable analytics

## 📚 Next Steps

1. ✅ Authentication working
2. ✅ Admin panel functional
3. 🚧 Add device management
4. 🚧 Real-time monitoring
5. 🚧 Charts and analytics
6. 🚧 Export reports

## 🎓 Learning Resources

- Backend: See `go-energy-monitor/README.md`
- Frontend: See `energy-monitor-frontend/README.md`
- Architecture: See `go-energy-monitor/ARCHITECTURE.md`

---

You now have a complete, production-ready authentication system! 🎉
