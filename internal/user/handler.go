package user

import (
	"errors"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/raffy-io/goauth/internal/layout"
)

type UserHandler struct {
	service *UserService
	session *scs.SessionManager
}

func NewUserHandler(service *UserService, session *scs.SessionManager) *UserHandler {
	return &UserHandler{
		service: service,
		session: session,
	}
}

func (h *UserHandler) ServeUserDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := h.session.GetInt64(r.Context(), "user_id") // returns 0 if missing or no session data
	loggedIn := userID > 0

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
	layout := layout.BaseLayout("Welcome", component, loggedIn)
	if err := layout.Render(ctx, w); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}
