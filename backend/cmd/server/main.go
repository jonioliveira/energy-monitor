package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jonioliveira/go-energy-monitor/configs"
	"github.com/jonioliveira/go-energy-monitor/internal/domain"
	"github.com/jonioliveira/go-energy-monitor/internal/handler"
	appMiddleware "github.com/jonioliveira/go-energy-monitor/internal/middleware"
	"github.com/jonioliveira/go-energy-monitor/internal/repository"
	"github.com/jonioliveira/go-energy-monitor/internal/service"
	"github.com/jonioliveira/go-energy-monitor/pkg/database"
	"github.com/jonioliveira/go-energy-monitor/pkg/jwt"
)

func main() {
	// Load configuration
	cfg, err := configs.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize database
	log.Println("Connecting to database...")
	db, err := database.NewPostgresDB(database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
		SSLMode:  cfg.Database.SSLMode,
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()
	log.Println("✅ Database connected successfully")

	// Run migrations
	log.Println("Running migrations...")
	if err := database.RunMigrations(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}
	log.Println("✅ Migrations completed")

	// Initialize JWT utility
	jwtUtil := jwt.NewJWTUtil(
		cfg.JWT.SecretKey,
		cfg.JWT.AccessTokenTTL,
		cfg.JWT.RefreshTokenTTL,
	)

	// Initialize repositories (Data Access Layer)
	userRepo := repository.NewPostgresUserRepository(db)

	// Initialize services (Business Logic Layer)
	authService := service.NewAuthService(userRepo, jwtUtil)
	userService := service.NewUserService(userRepo)

	// Initialize middleware
	authMiddleware := appMiddleware.NewAuthMiddleware(authService)

	// Initialize handlers (Presentation Layer)
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)

	// Setup router
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(middleware.Compress(5))

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:5173"}, // Add your frontend URLs
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// API routes
	r.Route("/api", func(r chi.Router) {
		// Public auth routes
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.RefreshToken)

			// Protected auth routes
			r.Group(func(r chi.Router) {
				r.Use(authMiddleware.Authenticate)
				r.Get("/me", authHandler.Me)
			})
		})

		// Protected user routes (requires authentication)
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.Authenticate)

			// Admin-only routes
			r.Route("/users", func(r chi.Router) {
				r.Use(authMiddleware.RequireRole(domain.RoleAdmin))
				r.Get("/", userHandler.GetAll)
				r.Get("/{id}", userHandler.GetByID)
				r.Delete("/{id}", userHandler.Delete)
			})

			// Add more protected routes here
			// r.Route("/devices", func(r chi.Router) { ... })
			// r.Route("/readings", func(r chi.Router) { ... })
		})
	})

	// Start server
	addr := ":" + cfg.Server.Port
	log.Printf("🚀 Server starting on http://localhost%s\n", addr)
	log.Println("📧 Default admin: admin@example.com / admin123")
	log.Println("📖 API Documentation:")
	log.Println("   POST   /api/auth/register   - Register new user")
	log.Println("   POST   /api/auth/login      - Login")
	log.Println("   POST   /api/auth/refresh    - Refresh token")
	log.Println("   GET    /api/auth/me         - Get current user (auth required)")
	log.Println("   GET    /api/users           - Get all users (admin only)")
	log.Println("   GET    /api/users/{id}      - Get user by ID (admin only)")
	log.Println("   DELETE /api/users/{id}      - Delete user (admin only)")

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
