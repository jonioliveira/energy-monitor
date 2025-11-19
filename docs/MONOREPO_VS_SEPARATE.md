# Monorepo vs Separate Repos - Decision Guide

## 🎯 Quick Decision Matrix

| Scenario | Recommendation |
|----------|----------------|
| Solo developer or small team (2-5) | ✅ **Monorepo** |
| Tightly coupled frontend/backend | ✅ **Monorepo** |
| Frequent API changes | ✅ **Monorepo** |
| Same deployment schedule | ✅ **Monorepo** |
| Learning/education project | ✅ **Monorepo** |
| Large team (20+) with separate teams | ❌ Separate Repos |
| Microservices architecture | ❌ Separate Repos |
| Different release cycles | ❌ Separate Repos |
| Public API (used by others) | ❌ Separate Repos |
| Different tech stacks per service | ⚠️ Either works |

## ✅ Monorepo Advantages

### 1. Simplified Development

**Monorepo:**
```bash
git clone energy-monitor
cd energy-monitor
make up
# Everything works!
```

**Separate Repos:**
```bash
git clone backend-repo
git clone frontend-repo
cd backend-repo && podman compose up
cd ../frontend-repo && npm install && npm run dev
# Configure frontend to point to backend
# Manage two repos
```

### 2. Atomic Changes

**Scenario:** Change API endpoint from `/users` to `/accounts`

**Monorepo:**
```bash
# Single commit changes both
git commit -m "refactor: rename users to accounts

- Backend: update endpoint
- Frontend: update API calls
- Types: update interfaces"
```

**Separate Repos:**
```bash
# Backend repo
git commit -m "refactor: rename users to accounts"
git push

# Now frontend is broken until you...

# Frontend repo  
git commit -m "fix: update API calls for accounts endpoint"
git push

# Need to coordinate timing
# Risk of breaking production
```

### 3. No Version Drift

**Monorepo:**
- Backend and frontend always compatible
- No "which version of frontend works with which backend?"
- No version matrix documentation needed

**Separate Repos:**
```
Backend v1.0 → Frontend v1.0, v1.1 ✅
Backend v1.1 → Frontend v1.2 only ✅
Backend v2.0 → Frontend v2.0+ ✅
Backend v1.0 → Frontend v2.0 ❌ BREAKS
```

### 4. Unified CI/CD

**Monorepo:**
```yaml
# .github/workflows/ci.yml
- Test backend
- Test frontend  
- Test integration
- Deploy both together
```

**Separate Repos:**
```yaml
# backend-repo/.github/workflows/ci.yml
- Test backend
- Deploy backend
- Trigger frontend tests? 🤔

# frontend-repo/.github/workflows/ci.yml
- Test frontend
- Wait for backend? 🤔
- Deploy frontend
```

### 5. Shared Tools & Configuration

**Monorepo:**
```
.gitignore           (one file)
.env.example         (one file)
composeyml   (orchestrates both)
Makefile             (all commands)
.github/workflows    (unified CI/CD)
```

**Separate Repos:**
```
backend/.gitignore
backend/.env.example
backend/composeyml

frontend/.gitignore
frontend/.env.example
frontend/composeyml

# Duplicate configuration
# Keep in sync manually
```

## ❌ Monorepo Challenges

### 1. Repository Size

```bash
# Can grow large over time
git clone energy-monitor  # 500MB+ with history

# Solutions:
- Shallow clone: git clone --depth=1
- Git LFS for large assets
- Periodic cleanup
```

### 2. Access Control

```
# Can't have:
- Backend team → backend-only access
- Frontend team → frontend-only access

# Everyone sees everything
```

### 3. Build Time

```bash
# CI runs tests for BOTH even if only one changed

# Solutions:
- Smart CI (only test what changed)
- Use tools like Nx or Turborepo
- Cache aggressively
```

### 4. Learning Curve

```
New backend dev needs to understand:
- Backend structure
- Frontend structure (even if not touching)
- Monorepo tools
- Deployment of both
```

## 🔄 When to Split to Separate Repos

### Signs You've Outgrown Monorepo:

1. **Different Release Cycles**
   ```
   Backend: Weekly releases
   Frontend: Multiple times per day
   → Separate repos allow independent deploys
   ```

2. **Different Teams**
   ```
   Backend team: 10 people
   Frontend team: 10 people
   Overlap: 0 people
   → Separate repos, separate ownership
   ```

3. **Public API**
   ```
   Backend used by:
   - Your frontend
   - Mobile app
   - Partners
   - Public developers
   → Backend needs its own versioning
   ```

4. **Microservices**
   ```
   Before: Monolith API + Frontend
   After: 
   - Auth Service
   - Payment Service
   - Notification Service
   - User Service
   - Frontend
   → Each service = separate repo
   ```

5. **Repository Size**
   ```
   git clone takes > 5 minutes
   CI builds take > 30 minutes
   Git operations slow
   → Consider splitting
   ```

## 🏢 Real-World Examples

### Companies Using Monorepos

- **Google** - Single monorepo with 2 billion lines of code
- **Facebook** - Monorepo for most services
- **Microsoft** - Windows is a monorepo
- **Uber** - Mobile apps in monorepo

**Why?**
- Atomic changes across services
- Easy refactoring
- Consistent tooling
- Code reuse

### Companies Using Separate Repos

- **Netflix** - Microservices, separate repos
- **Amazon** - "Two pizza teams", separate repos
- **Spotify** - Squads own their repos

**Why?**
- Independent deployment
- Team autonomy
- Clear boundaries
- Different tech stacks

## 📊 Comparison Table

| Aspect | Monorepo | Separate Repos |
|--------|----------|----------------|
| **Setup** | ⭐⭐⭐⭐⭐ Clone once | ⭐⭐⭐ Clone multiple |
| **API Sync** | ⭐⭐⭐⭐⭐ Automatic | ⭐⭐ Manual coordination |
| **CI/CD** | ⭐⭐⭐⭐⭐ Unified | ⭐⭐⭐ Separate pipelines |
| **Deployment** | ⭐⭐⭐ Together | ⭐⭐⭐⭐⭐ Independent |
| **Team Scale** | ⭐⭐⭐ Good for small | ⭐⭐⭐⭐⭐ Scales better |
| **Access Control** | ⭐⭐ All or nothing | ⭐⭐⭐⭐⭐ Granular |
| **Refactoring** | ⭐⭐⭐⭐⭐ Easy | ⭐⭐ Harder |
| **Independence** | ⭐⭐ Coupled | ⭐⭐⭐⭐⭐ Independent |

## 🎓 Recommendations by Project Size

### Small Project (1-3 developers)

✅ **Use Monorepo**

```
Pros:
- Simple to set up
- Easy to maintain
- Fast development

Cons:
- None at this scale
```

### Medium Project (4-10 developers)

✅ **Use Monorepo** (with good organization)

```
Structure:
energy-monitor/
├── backend/
├── frontend/
├── mobile/      (if applicable)
├── shared/      (common types)
└── docs/

Tools: Use Makefile or npm workspaces
```

### Large Project (10+ developers)

⚠️ **Consider Separate Repos** or **Monorepo with Tools**

**Option A: Enhanced Monorepo**
```
Use tools:
- Nx (smart builds)
- Turborepo (caching)
- Bazel (Google's tool)

Benefits:
- Keep monorepo benefits
- Scale to large teams
- Smart CI (only test changes)
```

**Option B: Separate Repos**
```
Split by domain:
- backend-api
- frontend-web
- mobile-app
- shared-types (npm package)

Use API versioning:
- /v1/users
- /v2/users
```

## 🛠️ Migration Guide

### From Monorepo to Separate Repos

```bash
# 1. Extract backend
git clone energy-monitor backend-repo
cd backend-repo
git filter-repo --path backend/ --path-rename backend/:

# 2. Extract frontend
git clone energy-monitor frontend-repo
cd frontend-repo
git filter-repo --path frontend/ --path-rename frontend/:

# 3. Update configs
# - Update CI/CD
# - Update podman compose
# - Add API versioning
# - Create shared types package
```

### From Separate Repos to Monorepo

```bash
# 1. Create monorepo
mkdir energy-monitor && cd energy-monitor
git init

# 2. Add backend
git subtree add --prefix=backend \
  https://github.com/user/backend-repo main

# 3. Add frontend
git subtree add --prefix=frontend \
  https://github.com/user/frontend-repo main

# 4. Add root configs
# - composeyml
# - Makefile
# - README.md
```

## 💡 Hybrid Approach

Some teams use a hybrid:

```
Repos:
1. core-monorepo/
   ├── backend/
   └── frontend/

2. mobile-app/         (separate)
3. analytics-service/  (separate)
4. shared-types/       (npm package)
```

**Benefits:**
- Core app in monorepo (fast development)
- Independent services separate (independent deployment)
- Shared types published as package

## 🎯 For This Project

**Recommendation: Monorepo** ✅

**Reasons:**
1. Small to medium team
2. Tightly coupled API
3. Same deployment schedule
4. Learning project
5. Backend changes = Frontend changes
6. Simple setup

**When to Split:**
- Team grows >10 people
- Add mobile app
- Add microservices
- Need independent deploys
- Open source the backend

## 📚 Tools for Monorepos

### JavaScript/TypeScript
- **Nx** - Smart build system
- **Turborepo** - High-performance build system
- **Lerna** - Manage JavaScript projects
- **npm workspaces** - Built into npm

### Go + JavaScript
- **Bazel** - Google's build tool
- **Pants** - Twitter's build system
- **Make** - Simple and effective (we use this!)

### Git Tools
- **git-subrepo** - Better than subtrees
- **git-filter-repo** - Split repos cleanly

## ✅ Final Verdict

**For energy-monitor project:**

```
✅ Monorepo
  - Single clone
  - Atomic changes
  - Simple CI/CD
  - Easy for new developers
  - API always in sync

Only split when you:
  - Have 10+ developers
  - Need independent deploys
  - Open source parts
  - Build microservices
```

**Start with monorepo. Split later if needed. Much easier than merging separate repos!**

---

**Remember:** The best architecture is the one your team can maintain. Start simple, evolve as needed.
