package admin

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/raffy-io/goauth/internal/db"
)

func AdminDashboardRoutes(queries *db.Queries, session *scs.SessionManager) http.Handler {
	r := chi.NewRouter()
	s := NewAdminService(queries)
	h := NewAdminHandler(s, session)

	r.Get("/dashboard", h.ServeAdminDashboard)
	return r
}
