package admin

import (
	"context"
	"database/sql"
	"errors"

	"github.com/raffy-io/goauth/internal/db"
)

type AdminService struct {
	queries *db.Queries
}

var ErrUserNotFound = errors.New("User not found")

func NewAdminService(queries *db.Queries) *AdminService {
	return &AdminService{
		queries: queries,
	}
}

func (s *AdminService) GetAdmin(ctx context.Context, id int64) (db.User, error) {
	user, err := s.queries.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return db.User{}, ErrUserNotFound
		}
	}

	return user, nil
}
