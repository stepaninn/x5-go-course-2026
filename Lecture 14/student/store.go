package usersdb

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

var errTODO = errors.New("TODO: implement database storage")

type Store struct{ db *sqlx.DB }

func Open(ctx context.Context, dsn string) (*Store, error) {
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) DB() *sqlx.DB { return s.db }
func (s *Store) Create(ctx context.Context, email, name string) (User, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()

	var user User

	query := `
		INSERT INTO users(email, name)
		VALUES($1,$2)
		RETURNING id, email, name, created_at
	`

	// почему бы просто GetContext() не использовать?
	if err := tx.QueryRowxContext(ctx, query, email, name).StructScan(&user); err != nil {
		return User{}, parseErrors(err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, err
	}

	return user, nil
}
func (s *Store) GetByID(ctx context.Context, id int64) (User, error) {
	query := `
		SELECT id, email, name, created_at
		FROM users WHERE id = $1
	`

	var user User
	if err := s.db.GetContext(ctx, &user, query, id); err != nil {
		return User{}, parseErrors(err)
	}

	return user, nil
}
func (s *Store) List(ctx context.Context, limit int) ([]User, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}

	query := `
		SELECT id, email, name, created_at
		FROM users ORDER BY id ASC LIMIT $1
	`

	users := make([]User, 0, limit)
	if err := s.db.SelectContext(ctx, &users, query, limit); err != nil {
		return []User{}, parseErrors(err)
	}

	return users, nil
}

func parseErrors(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "users_email_key" {
		return ErrEmailTaken
	}

	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}

	return err
}
