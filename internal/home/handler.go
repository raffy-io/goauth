package home

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/raffy-io/goauth/internal/renderer"
)

type HomeHandler struct {
	service  *HomeService
	session  *scs.SessionManager
	renderer *renderer.Renderer
}

func NewHomeHandler(service *HomeService, session *scs.SessionManager, renderer *renderer.Renderer) *HomeHandler {
	return &HomeHandler{
		service:  service,
		session:  session,
		renderer: renderer,
	}
}

func (h *HomeHandler) ServeHomepage(w http.ResponseWriter, r *http.Request) {
	component := Homepage()
	
	if err := h.renderer.Page(w,r, "Welcome",component); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}

}
