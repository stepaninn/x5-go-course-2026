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

func (s *UserService) Create(ctx context.Context, input user.CreateUserInput) (user.User, error) {
	return s.db.Create(ctx, input.Email, input.Name)
}

func (s *UserService) GetByID(ctx context.Context, id int64) (user.User, error) {
	return s.db.GetByID(ctx, id)
}

func (s *UserService) List(ctx context.Context, limit int) ([]user.User, error) {
	return s.db.List(ctx, limit)
}
