package usersdb

import (
	"context"
	"errors"
	"time"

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
	// TODO 2: BeginTxx, deferred Rollback, INSERT RETURNING, StructScan, Commit.
	// Map PostgreSQL 23505 for users_email_key to ErrEmailTaken.
	return User{}, errTODO
}
func (s *Store) GetByID(ctx context.Context, id int64) (User, error) {
	// TODO 3: GetContext; sql.ErrNoRows -> ErrNotFound.
	return User{}, errTODO
}
func (s *Store) List(ctx context.Context, limit int) ([]User, error) {
	// TODO 4: initialize non-nil slice, default 50 for limit<=0 or limit>100.
	// SELECT explicit columns ORDER BY id LIMIT $1.
	return nil, errTODO
}
