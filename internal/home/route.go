package home

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/raffy-io/goauth/internal/db"
)


func HomepageRoutes(queries *db.Queries,session *scs.SessionManager) http.Handler{
	r := chi.NewRouter()
	s := NewHomeService(*queries)
	h := NewHomeHandler(s,session)

	r.Get("/",h.ServeHomepage)

	return r
}