package auth

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/raffy-io/goauth/internal/db"
	"github.com/raffy-io/goauth/internal/renderer"
	"golang.org/x/oauth2"
)

func AuthRoutes(queries *db.Queries, session *scs.SessionManager, config *oauth2.Config) http.Handler {
	r := chi.NewRouter()
	rd := renderer.NewRenderer(session)
	s := NewAuthService(queries, config)
	h := NewAuthHandler(session, s,rd)

	r.Get("/google/login", h.LoginGoogle)
	r.Get("/google/callback", h.CallbackGoogle)
	r.Delete("/logout", h.Logout)

	r.Get("/admin/login", h.ServeAdminLogin)
	r.Post("/admin/login", h.LoginAdmin)

	return r
}
