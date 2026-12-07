package middleware

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/alexedwards/scs/v2"
)

type Auth struct {
	Sessions  *scs.SessionManager
	LoginPath string
	HomePath  string
}

func (a *Auth) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.Sessions.GetInt64(r.Context(), "user_id") <= 0 {
			slog.Info("unauthenticated request", "path", r.URL.Path)
			redirect(w, r, a.LoginPath)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (a *Auth) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.Sessions.GetString(r.Context(), "role") != "admin" {
			slog.Warn("unauthorized admin request", "path", r.URL.Path)
			redirect(w, r, a.HomePath)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// redirect handles both HTMX and normal requests in one place.
func redirect(w http.ResponseWriter, r *http.Request, path string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", path)
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value("user_id").(int64)
	return id, ok && id > 0
}
