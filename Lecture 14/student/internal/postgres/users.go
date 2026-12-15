package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	usermodel "usersdb/internal/user"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type Store struct{ db *sqlx.DB }

func Open(ctx context.Context, dsn string) (*Store, error) {
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) DB() *sqlx.DB { return s.db }

func (s *Store) CreateUser(ctx context.Context, email, name string) (usermodel.User, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return usermodel.User{}, err
	}
	defer tx.Rollback()

	var user usermodel.User

	const query = `
		INSERT INTO users(email, name)
		VALUES($1,$2)
		RETURNING id, email, name, created_at
	`

	// почему бы просто GetContext() не использовать?
	if err := tx.QueryRowxContext(ctx, query, email, name).StructScan(&user); err != nil {
		return usermodel.User{}, parseUserErrors(err)
	}

	if err := tx.Commit(); err != nil {
		return usermodel.User{}, err
	}

	return user, nil
}

func (s *Store) GetUserByID(ctx context.Context, id int64) (usermodel.User, error) {
	const query = `
		SELECT id, email, name, created_at
		FROM users WHERE id = $1
	`

	var user usermodel.User
	if err := s.db.GetContext(ctx, &user, query, id); err != nil {
		return usermodel.User{}, parseUserErrors(err)
	}

	return user, nil
}

func (s *Store) ListUsers(ctx context.Context, limit int) ([]usermodel.User, error) {
	const query = `
		SELECT id, email, name, created_at
		FROM users ORDER BY id ASC LIMIT $1
	`

	users := make([]usermodel.User, 0, limit)
	if err := s.db.SelectContext(ctx, &users, query, limit); err != nil {
		return []usermodel.User{}, parseUserErrors(err)
	}

	return users, nil
}

func parseUserErrors(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "users_email_key" {
		return usermodel.ErrEmailTaken
	}

	if errors.Is(err, sql.ErrNoRows) {
		return usermodel.ErrUserNotFound
	}

	return err
}
