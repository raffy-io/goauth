package auth

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/raffy-io/goauth/internal/db"
	"golang.org/x/oauth2"
)

func AuthRoutes(queries *db.Queries, session *scs.SessionManager, config *oauth2.Config) http.Handler {
	r := chi.NewRouter()
	s := NewAuthService(queries, config)
	h := NewAuthHandler(session, s)

	r.Get("/login", h.ServeUserLogin)
	r.Get("/google/login", h.LoginGoogle)
	r.Get("/google/callback", h.CallbackGoogle)
	r.Delete("/logout", h.Logout)

	r.Get("/admin/login", h.ServeAdminLogin)
	r.Post("/admin/login", h.LoginAdmin)

	return r
}
