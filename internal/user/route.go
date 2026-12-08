package user

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/raffy-io/goauth/internal/db"
	"github.com/raffy-io/goauth/internal/renderer"
)

func UserDashboardRoutes(queries *db.Queries, session *scs.SessionManager) http.Handler {
	r := chi.NewRouter()
	rd := renderer.NewRenderer(session)
	s := NewUserService(queries)
	h := NewUserHandler(s, session,rd)

	r.Get("/dashboard", h.ServeUserDashboard)
	return r
}
