package home

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/raffy-io/goauth/internal/layout"
)


type HomeHandler struct {
	service *HomeService
	session *scs.SessionManager
}

func NewHomeHandler(service *HomeService,session *scs.SessionManager) *HomeHandler{
	return &HomeHandler{
		service: service,
		session: session,
	}
}

func(h *HomeHandler) ServeHomepage(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()

	userID := h.session.GetInt64(r.Context(), "user_id") // returns 0 if missing or no session data
	loggedIn := userID > 0

	component := Homepage()
	layout := layout.BaseLayout("Welcome",component,loggedIn)
	if err := layout.Render(ctx,w);err != nil {
		http.Error(w,"Failed to render template",http.StatusInternalServerError)
		return
	}
}