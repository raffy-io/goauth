package user

import (
	"errors"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/raffy-io/goauth/internal/renderer"
)

type UserHandler struct {
	service *UserService
	session *scs.SessionManager
	renderer *renderer.Renderer
}

func NewUserHandler(service *UserService, session *scs.SessionManager,renderer *renderer.Renderer) *UserHandler {
	return &UserHandler{
		service: service,
		session: session,
		renderer: renderer,
	}
}

func (h *UserHandler) ServeUserDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := h.session.GetInt64(r.Context(), "user_id") // returns 0 if missing or no session data

	user, err := h.service.GetUser(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	component := UserDashboard(user)

	if err := h.renderer.Page(w,r,"Welcome",component); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}
