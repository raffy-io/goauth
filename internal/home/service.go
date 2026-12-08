package home

import "github.com/raffy-io/goauth/internal/db"

type HomeService struct {
	queries *db.Queries
}

func NewHomeService(queries db.Queries) *HomeService {
	return &HomeService{
		queries: &queries,
	}
}
