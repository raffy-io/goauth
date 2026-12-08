package renderer

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/alexedwards/scs/v2"
	"github.com/raffy-io/goauth/internal/layout"
)

type Renderer struct {
	session *scs.SessionManager
}

func NewRenderer(session *scs.SessionManager) *Renderer {
	return &Renderer{
		session: session,
	}
}

func (rd *Renderer) Page(w http.ResponseWriter, r *http.Request, title string, component templ.Component) error {

	userID := rd.session.GetInt64(r.Context(), "user_id") // returns 0 if missing or no session data
	loggedIn := userID > 0
	path := r.URL.Path

	role := rd.session.GetString(r.Context(),"role")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	layout := layout.BaseLayout(title, component, loggedIn, path,role)
	return layout.Render(r.Context(), w)

	
}
