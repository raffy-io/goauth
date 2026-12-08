package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/raffy-io/goauth"
	"github.com/raffy-io/goauth/internal/admin"
	"github.com/raffy-io/goauth/internal/auth"
	"github.com/raffy-io/goauth/internal/db"
	"github.com/raffy-io/goauth/internal/home"
	mdl "github.com/raffy-io/goauth/internal/middleware"
	"github.com/raffy-io/goauth/internal/user"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func main() {
	_ = godotenv.Load()

	// Create context that listens for the interrupt signal
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// OAuth2 Config
	googleOAuth := &oauth2.Config{
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint:     google.Endpoint,
	}

	// Database
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		slog.Error("DB_URL is required")
		os.Exit(1)
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		slog.Error("Failed to create connection pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		slog.Error("Failed to connect to database", "err", err)
		os.Exit(1)
	}

	// Run migrations
	sqlDB := stdlib.OpenDBFromPool(pool)

	if err := goauth.RunMigrations(ctx, sqlDB); err != nil {
		_ = sqlDB.Close()
		slog.Error("failed to run migrations", "err", err)
		return
	}

	if err := goauth.SeedInitialAdmin(ctx, sqlDB); err != nil {
		_ = sqlDB.Close()
		slog.Error("failed to seed admin", "err", err)
		return
	}

	if err := sqlDB.Close(); err != nil {
		slog.Error("failed to close migration db wrapper", "err", err)
		return
	}

	queries := db.New(pool)

	// Sessions
	isProduction := os.Getenv("APP_ENV") == "production"
	store := pgxstore.NewWithCleanupInterval(pool, 5*time.Minute)
	defer store.StopCleanup()

	sessionManager := newSessionManager(store, isProduction)

	// Routes setup
	r := chi.NewRouter()

	// 1. Static assets
	staticFS, err := fs.Sub(goauth.EmbeddedAssets, "static")
	if err != nil {
		slog.Error("cant find static assets", "error", err)
		os.Exit(1)
	}
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Public routes
	r.Group(func(r chi.Router) {
		cop := http.NewCrossOriginProtection() // CSRF protection
		r.Use(cop.Handler)
		configureRateLimiter(r) // Rate limiter
		r.Use(sessionManager.LoadAndSave)

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/home", http.StatusFound)
		})

		r.Mount("/home", home.HomepageRoutes(queries, sessionManager))
		r.Mount("/auth", auth.AuthRoutes(queries, sessionManager, googleOAuth))

		// Protected routes
		authMW := &mdl.Auth{
			Sessions:  sessionManager,
			LoginPath: "/auth/google/login",
			HomePath:  "/home",
		}

		r.Group(func(r chi.Router) {
			r.Use(authMW.RequireAuth)
			r.Mount("/user", user.UserDashboardRoutes(queries, sessionManager))

			r.Group(func(r chi.Router) {
				r.Use(authMW.RequireAdmin)
				r.Mount("/admin", admin.AdminDashboardRoutes(queries, sessionManager))
			})
		})

	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("Server listening", "port", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server failed", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	stop()
	slog.Info("Shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("Forced shutdown due to timeout", "err", err)
	}

	slog.Info("Server stopped cleanly")
}

// Helpers
func newSessionManager(store *pgxstore.PostgresStore, isProduction bool) *scs.SessionManager {
	sessionManager := scs.New()
	sessionManager.Store = store
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.Cookie.HttpOnly = true
	sessionManager.Cookie.SameSite = http.SameSiteLaxMode
	sessionManager.Cookie.Secure = isProduction

	return sessionManager
}

func clientIPKey(r *http.Request) (string, error) {
	ip := middleware.GetClientIP(r.Context())
	if ip == "" {
		return "unknown", nil
	}
	return httprate.CanonicalizeIP(ip), nil
}

func configureRateLimiter(r chi.Router) {
	trustedProxies, _ := strconv.Atoi(os.Getenv("TRUSTED_PROXIES"))
	if trustedProxies > 0 {
		r.Use(middleware.ClientIPFromXFFTrustedProxies(trustedProxies))
	} else {
		r.Use(middleware.ClientIPFromRemoteAddr)
	}

	r.Use(httprate.LimitBy(100, time.Minute, clientIPKey))
}
