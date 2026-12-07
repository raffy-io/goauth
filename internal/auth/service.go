package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/raffy-io/goauth/internal/db"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
)

const bcryptCost = 12

var ErrInvalidCredentials = errors.New("invalid email or password")

type GoogleUser struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

type AuthService struct {
	queries     *db.Queries
	oauthConfig *oauth2.Config
}

func NewAuthService(queries *db.Queries, oauthConfig *oauth2.Config) *AuthService {
	return &AuthService{
		queries:     queries,
		oauthConfig: oauthConfig,
	}
}

// Admin login
func (s *AuthService) ProcessAdminLogin(ctx context.Context, email, password string) (db.User, error) {
	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return db.User{}, ErrInvalidCredentials
		}
		return db.User{}, err
	}

	passwordHash := pgtype.Text{
		String: user.PasswordHash.String,
		Valid:  user.PasswordHash.String != "",
	}

	if !CheckPassword(password, passwordHash.String) {
		return db.User{}, ErrInvalidCredentials
	}
	return user, nil
}

// Google login
func (s *AuthService) GenerateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func (s *AuthService) AuthCodeURL(state string) string {
	return s.oauthConfig.AuthCodeURL(state, oauth2.SetAuthURLParam("prompt", "select_account"))
}

func (s *AuthService) AuthenticateGoogleUser(ctx context.Context, code string) (db.User, error) {
	// 1. Exchange authorization code for access token
	token, err := s.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return db.User{}, fmt.Errorf("exchange code: %w", err)
	}

	// 2. Fetch user profile using the token
	client := s.oauthConfig.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return db.User{}, fmt.Errorf("fetch userinfo: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return db.User{}, fmt.Errorf("userinfo unexpected status: %d", resp.StatusCode)
	}

	var gUser GoogleUser
	if err := json.NewDecoder(resp.Body).Decode(&gUser); err != nil {
		return db.User{}, fmt.Errorf("decode userinfo: %w", err)
	}

	// 3. Upsert user in Postgres via sqlc
	user, err := s.queries.UpsertOAuthUser(ctx, db.UpsertOAuthUserParams{
		GoogleID: pgtype.Text{
			String: gUser.ID,
			Valid:  gUser.ID != "",
		},
		Email:      gUser.Email,
		Name:       gUser.Name,
		PictureUrl: gUser.Picture,
	})

	if err != nil {
		return db.User{}, fmt.Errorf("upsert user: %w", err)
	}

	return user, nil
}

// Password helpers
func HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

func CheckPassword(password, hashedPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)) == nil
}
