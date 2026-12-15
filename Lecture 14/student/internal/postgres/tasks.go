package postgres

import (
	"context"
	"database/sql"
	"errors"

	"usersdb/internal/task"

	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Store) CreateTask(ctx context.Context, userID int64, title string) (task.Task, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return task.Task{}, err
	}
	defer tx.Rollback()

	var t task.Task

	const query = `
		INSERT INTO tasks(user_id, title)
		VALUES($1,$2)
		RETURNING id, user_id, title, done, created_at
	`

	if err := tx.GetContext(ctx, &t, query, userID, title); err != nil {
		return task.Task{}, parseTaskErrors(err)
	}

	if err := tx.Commit(); err != nil {
		return task.Task{}, err
	}

	return t, nil
}

func (s *Store) GetTaskByID(ctx context.Context, id int64) (task.Task, error) {
	const query = `
		SELECT id, user_id, title, done, created_at
		FROM tasks WHERE id = $1
	`

	var t task.Task
	if err := s.db.GetContext(ctx, &t, query, id); err != nil {
		return task.Task{}, parseTaskErrors(err)
	}

	return t, nil
}

func (s *Store) ListTasks(ctx context.Context, userID int64, limit int) ([]task.Task, error) {
	const query = `
		SELECT id, user_id, title, done, created_at
		FROM tasks WHERE user_id = $1 ORDER BY id ASC LIMIT $2
	`

	tasks := make([]task.Task, 0)
	if err := s.db.SelectContext(ctx, &tasks, query, userID, limit); err != nil {
		return []task.Task{}, parseTaskErrors(err)
	}

	return tasks, nil
}

func (s *Store) UpdateTaskStatus(ctx context.Context, id int64) (task.Task, error) {
	const query = `
		UPDATE tasks
		SET done = NOT done
		WHERE id = $1
		RETURNING id, user_id, title, done, created_at
	`

	var updated task.Task
	if err := s.db.GetContext(ctx, &updated, query, id); err != nil {
		return task.Task{}, parseTaskErrors(err)
	}

	return updated, nil
}

func (s *Store) DeleteTask(ctx context.Context, id int64) (task.Task, error) {
	const query = `
		DELETE FROM tasks
		WHERE id = $1
		RETURNING id, user_id, title, done, created_at
	`

	var deleted task.Task
	if err := s.db.GetContext(ctx, &deleted, query, id); err != nil {
		return task.Task{}, parseTaskErrors(err)
	}

	return deleted, nil
}

func parseTaskErrors(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23503" &&
		pgErr.ConstraintName == "tasks_user_id_fkey" {
		return task.ErrOwnerNotFound
	}

	if errors.Is(err, sql.ErrNoRows) {
		return task.ErrTaskNotFound
	}

	return err
}
