package auth

import (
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

func(h *AuthHandler) ServeLogin(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()
	component := UserLogin()
	layout := layout.BaseLayout("Login",component)
	if err := layout.Render(ctx,w); err != nil{
		http.Error(w,"Failed to render template",http.StatusInternalServerError)
		return
	}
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
		http.Error(w, "Authentication failed", http.StatusUnauthorized)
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

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.session.Destroy(r.Context()); err != nil {
		slog.Error("failed to destroy session", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
