package user

import (
	"context"
	"database/sql"
	"errors"

	"github.com/raffy-io/goauth/internal/db"
)

type UserService struct {
	queries *db.Queries
}

var ErrUserNotFound = errors.New("User not found")

func NewUserService(queries *db.Queries) *UserService {
	return &UserService{
		queries: queries,
	}
}

func (s *UserService) GetUser(ctx context.Context, id int64) (db.User, error) {
	user, err := s.queries.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return db.User{}, ErrUserNotFound
		}
	}

	return user, nil
}
