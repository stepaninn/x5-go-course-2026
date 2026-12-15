package service

import (
	"context"
	"usersdb/internal/postgres"
	"usersdb/internal/user"
)

type UserService struct {
	db *postgres.Store
}

func NewUserService(db *postgres.Store) *UserService {
	return &UserService{db: db}
}

func (s *UserService) CreateUser(ctx context.Context, input user.CreateUserInput) (user.User, error) {
	return s.db.CreateUser(ctx, input.Email, input.Name)
}

func (s *UserService) GetUserByID(ctx context.Context, id int64) (user.User, error) {
	return s.db.GetUserByID(ctx, id)
}

func (s *UserService) ListUsers(ctx context.Context, limit int) ([]user.User, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}

	return s.db.ListUsers(ctx, limit)
}
