package main

import (
	"context"
	"errors"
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
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	// Create context that listens for the interrupt signal
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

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

	// Sessions
	isProduction := os.Getenv("APP_ENV") == "production"
	store := pgxstore.NewWithCleanupInterval(pool, 5*time.Minute)
	defer store.StopCleanup()

	sessionManager := newSessionManager(store, isProduction)

	// Middlewares
	r := chi.NewRouter()
	cop := http.NewCrossOriginProtection() // CSRF protection
	r.Use(cop.Handler)
	configureRateLimiter(r) // Rate limiter
	r.Use(sessionManager.LoadAndSave)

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
