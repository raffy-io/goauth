package auth

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/raffy-io/goauth/internal/layout"
	"golang.org/x/oauth2"
)

type AuthHandler struct {
	session *scs.SessionManager
	svc     *AuthService
	config  *oauth2.Config
}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Locale        string `json:"locale"`
}

func NewAuthHandler(session *scs.SessionManager, service *AuthService, config *oauth2.Config) *AuthHandler {
	return &AuthHandler{
		session: session,
		svc:     service,
		config:  config,
	}
}

func (h *AuthHandler) loginHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	component := UserLogin()
	layout := layout.BaseLayout("Login",component)
	if err := layout.Render(ctx,w); err != nil {
		http.Error(w,"Failed to render template",http.StatusInternalServerError)
		return
	}
}

func (h *AuthHandler) logoutHandler(w http.ResponseWriter, r *http.Request) {
	if err := h.session.Destroy(r.Context()); err != nil {
		http.Error(w, "failed to log out", http.StatusInternalServerError)
		return
	}
	slog.Info("logged out")
	http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
}

func (h *AuthHandler) oauthHandler(w http.ResponseWriter, r *http.Request) {
	url := h.config.AuthCodeURL("state", oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "select_account"))
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (h *AuthHandler) oauthCallbackHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing oauth code", http.StatusBadRequest)
		return
	}

	token, err := h.config.Exchange(r.Context(), code)
	if err != nil {
		http.Error(w, "failed to exchange token", http.StatusBadRequest)
		return
	}

	client := h.config.Client(r.Context(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		http.Error(w, "failed to fetch user info", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		http.Error(w, "unexpected userinfo status", http.StatusBadGateway)
		return
	}

	var info GoogleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		http.Error(w, "failed to decode user info", http.StatusInternalServerError)
		return
	}
	if err := h.session.RenewToken(r.Context()); err != nil {
		slog.Error("failed to renew session token", "err", err, "path", r.URL.Path)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	// Next step: upsert user in DB via service layer and store session key
	h.session.Put(r.Context(), "user_id", info.ID)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}
