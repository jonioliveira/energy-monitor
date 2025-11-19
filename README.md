# Energy Monitor - Monorepo

Production-ready full-stack application with Go backend + Next.js frontend in a single repository.

## 📁 Monorepo Structure

```
energy-monitor/
├── 📄 Root Configuration
│   ├── .gitignore              # Ignores for entire repo
│   ├── .env.example            # Environment variables template
│   ├── composeyml      # Orchestrates all services
│   ├── Makefile                # Common commands
│   └── README.md               # This file
│
├── 🔧 backend/                 # Go API (Clean Architecture)
│   ├── cmd/server/main.go      # Entry point
│   ├── internal/               # Application code
│   │   ├── domain/             # Business entities
│   │   ├── repository/         # Data access
│   │   ├── service/            # Business logic + JWT
│   │   ├── handler/            # HTTP handlers
│   │   └── middleware/         # Auth middleware
│   ├── pkg/                    # Reusable packages
│   ├── configs/                # Configuration
│   ├── Dockerfile              # Backend container
│   ├── go.mod                  # Go dependencies
│   └── README.md               # Backend docs
│
├── 🎨 frontend/                # Next.js 14 App
│   ├── app/                    # Pages (App Router)
│   │   ├── page.tsx            # Home
│   │   ├── login/              # Login page
│   │   ├── register/           # Register page
│   │   ├── dashboard/          # Dashboard (protected)
│   │   └── admin/              # Admin panel (admin only)
│   ├── components/             # React components
│   ├── lib/                    # API client + state
│   ├── types/                  # TypeScript types
│   ├── Dockerfile              # Frontend container
│   ├── package.json            # Node dependencies
│   └── README.md               # Frontend docs
│
└── 📚 Documentation
    ├── docs/                   # Additional documentation
    └── .github/                # GitHub Actions CI/CD
```

## 🎯 Why Monorepo?

### ✅ Benefits

1. **Atomic Changes**
   ```bash
   # Change API endpoint + update frontend in ONE commit
   git commit -m "Add device management endpoint + UI"
   ```

2. **API Contract Sync**
   - Backend and frontend always in sync
   - No "forgot to update frontend" issues
   - TypeScript types can be generated from Go

3. **Simplified Development**
   ```bash
   git clone <repo>
   make install
   make up
   # Everything works!
   ```

4. **Unified Documentation**
   - Single README
   - Architecture docs in one place
   - Easier for new developers

5. **Single CI/CD Pipeline**
   ```yaml
   # Test both backend and frontend together
   # Deploy both together
   # No coordination needed
   ```

6. **Shared Tooling**
   - One `.gitignore`
   - One `composeyml`
   - Shared scripts in `Makefile`

### ⚖️ vs. Separate Repos

| Aspect | Monorepo (This) | Separate Repos |
|--------|----------------|----------------|
| Setup | `git clone` once | Clone 2 repos |
| API Changes | Single commit | 2 PRs, coordination |
| Documentation | Centralized | Scattered |
| New Developer | One repo to learn | Two repos |
| Deployment | Deploy together | Deploy separately |
| Version Control | Synced by default | Can drift apart |

## 🚀 Quick Start

### Prerequisites

- Node.js 20+
- Go 1.21+
- Docker & Docker Compose
- Make (optional but recommended)

### Option 1: Docker Compose (Recommended)

```bash
# 1. Clone repository
git clone <your-repo-url>
cd energy-monitor

# 2. Configure environment
cp .env.example .env
# Edit .env and change JWT_SECRET

# 3. Start everything
make up

# Or without make:
podman compose up -d
```

✅ **Done!**
- Backend: http://localhost:8080
- Frontend: http://localhost:3000
- Database: localhost:5432

### Option 2: Local Development

```bash
# 1. Install dependencies
make install

# 2. Start backend (Terminal 1)
make dev-backend

# 3. Start frontend (Terminal 2)
make dev-frontend
```

## 🔧 Common Commands

```bash
# Development
make dev-backend      # Start Go server
make dev-frontend     # Start Next.js dev server
make install          # Install all dependencies

# Docker
make up               # Start all services
make down             # Stop all services
make logs             # View all logs
make logs-backend     # Backend logs only
make logs-frontend    # Frontend logs only

# Build
make build            # Build both
make build-backend    # Build Go binary
make build-frontend   # Build Next.js production

# Testing
make test             # Run all tests
make test-backend     # Backend tests only
make test-frontend    # Frontend tests only

# Utility
make clean            # Clean build artifacts
make lint             # Run linters
```

## 📝 Development Workflow

### Adding a New Feature

Example: Add device management

**1. Create backend endpoint**
```bash
cd backend

# Add domain entity
vim internal/domain/device.go

# Add repository
vim internal/repository/device_repository.go

# Add service
vim internal/service/device_service.go

# Add handler
vim internal/handler/device_handler.go

# Wire up in main.go
vim cmd/server/main.go
```

**2. Create frontend UI**
```bash
cd frontend

# Add TypeScript types
vim types/device.ts

# Add API functions
vim lib/api.ts

# Create page
vim app/devices/page.tsx
```

**3. Commit atomically**
```bash
# Both changes in ONE commit
git add backend/ frontend/
git commit -m "feat: add device management

- Backend: device CRUD endpoints
- Frontend: device management UI
- Database: devices table migration"
```

### Working on Backend Only

```bash
cd backend
go run ./cmd/server

# Make changes
# Test with curl or Postman
curl http://localhost:8080/api/users
```

### Working on Frontend Only

```bash
cd frontend
npm run dev

# Frontend connects to running backend
# Make UI changes
# See changes at http://localhost:3000
```

## 🌿 Git Strategy

### Branch Structure

```
main (production)
└── develop (staging)
    ├── feature/add-devices
    ├── feature/email-notifications
    └── bugfix/token-refresh
```

### Commit Convention

```bash
# Format
<type>(<scope>): <subject>

# Examples
feat(backend): add device CRUD endpoints
feat(frontend): add device management UI
fix(auth): resolve token refresh issue
docs: update API documentation
chore(deps): update Go dependencies
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Formatting
- `refactor`: Code restructuring
- `test`: Adding tests
- `chore`: Maintenance

**Scopes:**
- `backend`: Go API changes
- `frontend`: Next.js changes
- `db`: Database changes
- `docker`: Docker config
- `ci`: CI/CD changes

## 🔄 CI/CD with GitHub Actions

### Workflow Structure

```yaml
.github/workflows/
├── backend-ci.yml      # Backend tests & build
├── frontend-ci.yml     # Frontend tests & build
└── deploy.yml          # Deploy both together
```

### On Pull Request

```
1. Run backend tests
2. Run frontend tests
3. Build backend
4. Build frontend
5. Run integration tests
6. Comment with results
```

### On Merge to Main

```
1. Build Docker images
2. Push to registry
3. Deploy backend
4. Deploy frontend
5. Run smoke tests
```

## 🐳 Docker Deployment

### Development

```bash
# Start everything
podman compose up

# Rebuild after changes
podman compose up --build

# View logs
podman compose logs -f backend
podman compose logs -f frontend
```

### Production

```bash
# Use production compose file
podman compose -f composeprod.yml up -d

# Or with separate images
docker build -t energy-backend:latest ./backend
docker build -t energy-frontend:latest ./frontend
```

## 📊 Project Statistics

```bash
# Lines of code
cloc backend/ frontend/

# Dependencies
cd backend && go list -m all | wc -l
cd frontend && npm list --depth=0 | wc -l

# Git stats
git log --oneline | wc -l
```

## 🔐 Environment Variables

### Root `.env`

```env
# Affects all services
DB_USER=postgres
DB_PASSWORD=postgres
JWT_SECRET=your-secret-key
```

### Backend `.env`

```env
# Backend-specific (optional override)
PORT=8080
DB_HOST=localhost
```

### Frontend `.env.local`

```env
# Frontend-specific
NEXT_PUBLIC_API_URL=http://localhost:8080
```

**Priority:** `backend/.env` > root `.env`

## 🧪 Testing Strategy

### Backend Tests

```bash
cd backend
go test ./...                    # All tests
go test -v ./internal/service/   # Service layer
go test -cover ./...             # With coverage
```

### Frontend Tests

```bash
cd frontend
npm test                # Unit tests
npm run test:e2e        # E2E tests (if configured)
```

### Integration Tests

```bash
# Start services
make up

# Run integration tests
./scripts/integration-tests.sh

# Or manually
curl http://localhost:8080/health
curl http://localhost:3000
```

## 📚 Documentation

- **Root README** (this file) - Monorepo overview
- `backend/README.md` - Backend architecture
- `backend/ARCHITECTURE.md` - Clean Architecture deep-dive
- `frontend/README.md` - Frontend guide
- `docs/` - Additional documentation

## 🤝 Contributing

### For New Developers

1. **Clone and setup**
   ```bash
   git clone <repo>
   cd energy-monitor
   cp .env.example .env
   make install
   ```

2. **Start development**
   ```bash
   make up
   # Open http://localhost:3000
   ```

3. **Make changes**
   - Backend: `cd backend/`
   - Frontend: `cd frontend/`

4. **Test changes**
   ```bash
   make test
   ```

5. **Commit**
   ```bash
   git add .
   git commit -m "feat: your feature"
   git push
   ```

### Pull Request Process

1. Create feature branch
2. Make changes
3. Write tests
4. Run `make test`
5. Run `make lint`
6. Push and create PR
7. Wait for CI checks
8. Get review
9. Merge!

## 🔧 Troubleshooting

### "Port already in use"

```bash
# Kill processes on port 8080 and 3000
lsof -ti:8080 | xargs kill -9
lsof -ti:3000 | xargs kill -9

# Or change ports in .env
BACKEND_PORT=8081
FRONTEND_PORT=3001
```

### "Cannot connect to database"

```bash
# Check if PostgreSQL is running
podman compose ps

# Restart database
podman compose restart postgres

# View logs
podman compose logs postgres
```

### "Frontend can't reach backend"

```bash
# Check backend is running
curl http://localhost:8080/health

# Check frontend .env.local
cat frontend/.env.local
# Should have: NEXT_PUBLIC_API_URL=http://localhost:8080
```

### "Dependencies not found"

```bash
# Reinstall everything
make clean
make install
```

## 🎓 Best Practices

### 1. Keep Services Independent

```
❌ Don't: Import frontend code in backend
❌ Don't: Import backend code in frontend
✅ Do: Communicate via API only
```

### 2. Atomic Commits

```
✅ Good:
feat: add device management
- Backend API endpoints
- Frontend UI
- Database migration

❌ Bad:
"Fixed stuff"
"WIP"
"More changes"
```

### 3. Documentation

```
✅ Update docs with code changes
✅ Comment complex logic
✅ Keep README current
❌ Don't commit without docs
```

### 4. Testing

```
✅ Write tests for new features
✅ Run tests before pushing
✅ Fix failing tests immediately
```

## 🚀 Deployment

### Vercel (Frontend) + Railway (Backend)

```bash
# Frontend to Vercel
cd frontend
vercel deploy

# Backend to Railway
cd backend
railway up
```

### Single VPS

```bash
# Clone on server
git clone <repo>
cd energy-monitor

# Start with podman compose
podman compose -f composeprod.yml up -d
```

### Kubernetes

```bash
# Apply manifests
kubectl apply -f k8s/
```

## 📈 Scaling

### Horizontal Scaling

```yaml
# composeyml
backend:
  deploy:
    replicas: 3

frontend:
  deploy:
    replicas: 2
```

### Load Balancer

```
          ┌──────────┐
Internet →│   Nginx  │
          └────┬─────┘
               ├──→ Frontend 1
               ├──→ Frontend 2
               ├──→ Backend 1
               ├──→ Backend 2
               └──→ Backend 3
```

## 🎯 When to Split into Separate Repos?

Consider splitting if:
- [ ] Different teams own backend/frontend
- [ ] Services deploy independently on different schedules
- [ ] Repos become too large (>1GB)
- [ ] Need different access controls
- [ ] Microservices architecture

Until then, **monorepo is simpler!**

## 🆚 Alternative: Separate Repos

If you prefer separate repos:

```bash
# Backend repo
git clone backend-repo
cd backend
podman compose up

# Frontend repo (separate clone)
git clone frontend-repo
cd frontend
npm install
npm run dev
```

See `docs/separate-repos.md` for migration guide.

## 📞 Support

- **Backend Issues:** Open issue with `[backend]` tag
- **Frontend Issues:** Open issue with `[frontend]` tag
- **Infrastructure:** Open issue with `[infra]` tag

## 📝 License

MIT

---

**This monorepo structure keeps your full-stack application organized, maintainable, and easy to develop!** 🚀
