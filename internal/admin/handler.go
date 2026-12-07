package admin

import (
	"errors"
	"net/http"

	"github.com/alexedwards/scs/v2"
)

type AdminHandler struct {
	service *AdminService
	session *scs.SessionManager
}

func NewAdminHandler(service *AdminService, session *scs.SessionManager) *AdminHandler {
	return &AdminHandler{
		service: service,
		session: session,
	}
}

func (h *AdminHandler) ServeAdminDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := h.session.Get(ctx, "user_id").(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	loggedIn := userID > 0

	user, err := h.service.GetAdmin(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	component := AdminDashboard("Welcome Admin", user, loggedIn)
	if err := component.Render(ctx, w); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}

}
