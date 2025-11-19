# Energy Monitor Frontend

Modern Next.js 14 frontend with JWT authentication, Tailwind CSS, and DaisyUI components.

## 🎨 Tech Stack

- **Next.js 14** - React framework with App Router
- **TypeScript** - Type safety
- **Tailwind CSS** - Utility-first CSS
- **DaisyUI** - Beautiful Tailwind components
- **Zustand** - State management
- **Axios** - HTTP client with interceptors
- **React Hook Form** - Form validation
- **JWT** - Authentication tokens

## 🚀 Quick Start

### 1. Install Dependencies

```bash
npm install
```

### 2. Configure Environment

```bash
cp .env.local.example .env.local
```

Edit `.env.local`:
```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

### 3. Run Development Server

```bash
npm run dev
```

Open [http://localhost:3000](http://localhost:3000)

## 📁 Project Structure

```
energy-monitor-frontend/
├── app/                          # Next.js 14 App Router
│   ├── layout.tsx                # Root layout with Navbar
│   ├── page.tsx                  # Home page
│   ├── login/page.tsx            # Login page
│   ├── register/page.tsx         # Register page
│   ├── dashboard/page.tsx        # User dashboard (protected)
│   └── admin/page.tsx            # Admin panel (admin only)
├── components/
│   ├── Navbar.tsx                # Navigation with auth state
│   └── ProtectedRoute.tsx        # Route protection wrapper
├── lib/
│   ├── api.ts                    # Axios instance + JWT interceptors
│   └── auth-store.ts             # Zustand auth store
├── types/
│   └── auth.ts                   # TypeScript types
└── public/                       # Static assets
```

## 🔑 Authentication Flow

### Login/Register
```typescript
// User submits form
await authStore.login({ email, password });
// ↓
// API call to backend
POST /api/auth/login
// ↓
// Backend returns JWT tokens
{ access_token, refresh_token, user }
// ↓
// Store in localStorage
// ↓
// Redirect to /dashboard
```

### Protected Routes
```typescript
// User visits /dashboard
// ↓
// ProtectedRoute component checks auth
if (!isAuthenticated) redirect('/login')
// ↓
// All API calls include JWT token
Authorization: Bearer {access_token}
```

### Token Refresh (Automatic)
```typescript
// Access token expired (401 response)
// ↓
// Axios interceptor catches error
// ↓
// POST /api/auth/refresh with refresh_token
// ↓
// Get new access_token
// ↓
// Retry original request
// ↓
// User never notices!
```

## 🎯 Key Features

### 1. Automatic Token Refresh
The API client automatically refreshes expired access tokens using the refresh token.

### 2. Route Protection
```tsx
<ProtectedRoute>
  <DashboardContent />
</ProtectedRoute>

<ProtectedRoute requireAdmin>
  <AdminContent />
</ProtectedRoute>
```

### 3. Form Validation
```tsx
const { register, handleSubmit, formState: { errors } } = useForm();

<input
  {...register('email', {
    required: 'Email is required',
    pattern: { value: /^[A-Z0-9._%+-]+@.../, message: 'Invalid email' }
  })}
/>
```

### 4. State Management
```tsx
const { user, isAuthenticated, login, logout } = useAuthStore();
```

## 📄 Pages Overview

### Home (`/`)
- Hero section with features
- Tech stack badges
- Call-to-action buttons

### Login (`/login`)
- Email/password form
- Form validation
- Demo credentials display
- Auto-redirect after login

### Register (`/register`)
- Registration form
- Password confirmation
- Auto-login after registration

### Dashboard (`/dashboard`) 🔒
- User stats cards
- Account information
- Quick actions
- Recent activity table

### Admin Panel (`/admin`) 🔒👑
- User management table
- System statistics
- Delete users
- Export functionality (coming soon)

## 🔐 API Integration

### API Client (`lib/api.ts`)

```typescript
import api from '@/lib/api';

// Automatically includes JWT token
const response = await api.get('/users');

// Token refresh happens automatically on 401
```

### Request Interceptor
```typescript
// Adds Authorization header to all requests
config.headers.Authorization = `Bearer ${accessToken}`;
```

### Response Interceptor
```typescript
// Handles 401 errors
if (error.status === 401) {
  // Refresh token
  // Retry request
}
```

## 🎨 DaisyUI Themes

Change theme in `app/layout.tsx`:

```tsx
<html data-theme="light">  // or "dark", "cupcake", "cyberpunk"
```

Available themes:
- `light` - Default light theme
- `dark` - Dark theme
- `cupcake` - Soft pastel colors
- `cyberpunk` - Neon colors

## 🔨 Available Scripts

```bash
# Development
npm run dev          # Start dev server (http://localhost:3000)

# Production
npm run build        # Build for production
npm start            # Start production server

# Linting
npm run lint         # Run ESLint
```

## 🐳 Docker Deployment

### Build and Run

```bash
# Build image
docker build -t energy-monitor-frontend .

# Run container
docker run -p 3000:3000 \
  -e NEXT_PUBLIC_API_URL=http://localhost:8080 \
  energy-monitor-frontend
```

### Docker Compose

```bash
podman compose up -d
```

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `NEXT_PUBLIC_API_URL` | Backend API URL | `http://localhost:8080` |

⚠️ **Important:** Variables prefixed with `NEXT_PUBLIC_` are exposed to the browser.

## 🎨 Styling with Tailwind & DaisyUI

### Tailwind Utilities
```tsx
<div className="flex items-center justify-between p-4 bg-base-100">
  <h1 className="text-2xl font-bold">Title</h1>
</div>
```

### DaisyUI Components
```tsx
<button className="btn btn-primary">Click Me</button>
<div className="card shadow-xl">...</div>
<div className="alert alert-info">...</div>
```

## 📱 Responsive Design

All components are mobile-first and responsive:

```tsx
<div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
  {/* Stacks on mobile, 2 cols on tablet, 3 cols on desktop */}
</div>
```

## 🧪 Testing

### Manual Testing Checklist

- [ ] Login with valid credentials
- [ ] Login with invalid credentials
- [ ] Register new user
- [ ] Access dashboard (authenticated)
- [ ] Access admin panel (admin role)
- [ ] Logout
- [ ] Try accessing protected route while logged out
- [ ] Token refresh (wait 15 minutes)

### Test Users

**Admin:**
- Email: `admin@example.com`
- Password: `admin123`

**Regular User:**
- Create via registration

## 🔒 Security Features

1. **JWT in localStorage** - Tokens stored client-side
2. **Token expiration** - Access token expires in 15 minutes
3. **Automatic refresh** - Seamless token renewal
4. **Route protection** - Client-side route guards
5. **Role-based access** - Admin vs User permissions
6. **XSS protection** - React's built-in escaping
7. **HTTPS ready** - Works with TLS/SSL

## 🚧 Roadmap

- [ ] Add device management
- [ ] Real-time energy monitoring
- [ ] Charts and graphs
- [ ] Export reports (PDF/CSV)
- [ ] User settings page
- [ ] Email notifications
- [ ] Dark mode toggle
- [ ] PWA support

## 🤝 Integration with Backend

This frontend is designed to work with the Go JWT API:

```
Backend (Go):          Frontend (Next.js):
http://localhost:8080  http://localhost:3000
│                      │
├── /api/auth/login ───┤
├── /api/auth/register │
├── /api/auth/refresh  │
├── /api/auth/me       │
└── /api/users ────────┘
```

## 📚 Learn More

- [Next.js Documentation](https://nextjs.org/docs)
- [Tailwind CSS](https://tailwindcss.com/docs)
- [DaisyUI Components](https://daisyui.com/components/)
- [Zustand State Management](https://github.com/pmndrs/zustand)
- [React Hook Form](https://react-hook-form.com/)

## 🐛 Troubleshooting

### "Network Error" / Can't connect to API

1. Check backend is running: `http://localhost:8080/health`
2. Check `NEXT_PUBLIC_API_URL` in `.env.local`
3. Check CORS settings in backend

### "Token expired" / Automatic logout

- Access tokens expire in 15 minutes (by design)
- Refresh should happen automatically
- Check browser console for errors

### Build errors

```bash
# Clear cache and rebuild
rm -rf .next
rm -rf node_modules
npm install
npm run build
```

## 📝 License

MIT

---

Built with ❤️ using Next.js 14, Tailwind CSS, and DaisyUI
