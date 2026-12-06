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
	s := NewAuthService(queries)
	h := NewAuthHandler(session, s, config)

	r.Get("/login", h.loginHandler)
	r.Get("/oauth", h.oauthHandler)
	r.Get("/callback", h.oauthCallbackHandler)
	r.Delete("/logout", h.logoutHandler)
	return r
}
