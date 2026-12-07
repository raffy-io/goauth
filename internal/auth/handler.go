package auth

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/raffy-io/goauth/internal/layout"
)

const (
	sessionOAuthState = "oauth_state"
	sessionUserID     = "user_id"
)

type AuthHandler struct {
	session *scs.SessionManager
	service *AuthService
}

func NewAuthHandler(session *scs.SessionManager, service *AuthService) *AuthHandler {
	return &AuthHandler{
		session: session,
		service: service,
	}
}

func (h *AuthHandler) ServeAdminLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	form := NewAdminForm("", "")
	component := AdminLogin(form)
	if err := component.Render(ctx, w); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

func (h *AuthHandler) ServeUserLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := h.session.GetInt64(r.Context(), "user_id") // returns 0 if missing or no session data
	loggedIn := userID > 0

	component := UserLogin()
	layout := layout.BaseLayout("Login", component, loggedIn)
	if err := layout.Render(ctx, w); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

func (h *AuthHandler) LoginAdmin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	form := NewAdminForm(r.PostFormValue("email"), r.PostFormValue("password"))
	form.Validate()
	if !form.Valid() {
		// 1. Return 422 UnprocessableEntity for validation failures
		w.WriteHeader(http.StatusUnprocessableEntity)

		if err := AdminLoginForm(form).Render(ctx, w); err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}

		return
	}

	user, err := h.service.ProcessAdminLogin(ctx, form.Email, form.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			form.AddError("email", "invalid email or password")
			form.AddError("password", "invalid email or password")

			w.WriteHeader(http.StatusUnprocessableEntity)
			if err := AdminLoginForm(form).Render(ctx, w); err != nil {
				http.Error(w, "Failed to render template", http.StatusInternalServerError)
				return
			}
			return
		}
		slog.Error("login failed", "err", err, "path", r.URL.Path)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := h.session.RenewToken(ctx); err != nil {
		slog.Error("failed to renew session token", "err", err, "path", r.URL.Path)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	h.session.Put(ctx, "user_id", user.ID)
	h.session.Put(ctx, "role", user.Role)

	// 5. Send HX-Redirect header for HTMX clients
	w.Header().Set("HX-Redirect", "/admin/dashboard")
	w.WriteHeader(http.StatusOK)
}

func (h *AuthHandler) LoginGoogle(w http.ResponseWriter, r *http.Request) {
	state, err := h.service.GenerateState()
	if err != nil {
		slog.Error("failed to generate oauth state", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Save state in scs (backed by pgxstore) before redirecting
	h.session.Put(r.Context(), sessionOAuthState, state)

	http.Redirect(w, r, h.service.AuthCodeURL(state), http.StatusTemporaryRedirect)
}

func (h *AuthHandler) CallbackGoogle(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// PopString retrieves and deletes the state in one step
	expectedState := h.session.PopString(ctx, sessionOAuthState)
	if expectedState == "" || expectedState != r.URL.Query().Get("state") {
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Missing authorization code", http.StatusBadRequest)
		return
	}

	user, err := h.service.AuthenticateGoogleUser(ctx, code)
	if err != nil {
		slog.Error("google authentication failed", "err", err)
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	// Always renew the session ID on privilege/login changes
	if err := h.session.RenewToken(ctx); err != nil {
		slog.Error("failed to renew session token", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Store user.ID (e.g., int64 or string UUID) in scs
	h.session.Put(ctx, sessionUserID, user.ID)

	http.Redirect(w, r, "/user/dashboard", http.StatusSeeOther)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.session.Destroy(r.Context()); err != nil {
		slog.Error("failed to destroy session", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// 5. Send HX-Redirect header for HTMX clients
	w.Header().Set("HX-Redirect", "/auth/login")
	w.WriteHeader(http.StatusOK)
}

// Helpers
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("Failed to encode json response", "err", err)
	}
}
