package service

import (
	"context"
	"usersdb/internal/postgres"
	"usersdb/internal/task"
)

type TaskService struct {
	db *postgres.Store
}

func NewTaskService(db *postgres.Store) *TaskService {
	return &TaskService{db: db}
}

func (s *TaskService) CreateTask(ctx context.Context, input task.CreateTaskInput) (task.Task, error) {
	return s.db.CreateTask(ctx, input.UserID, input.Title)
}

func (s *TaskService) GetTaskByID(ctx context.Context, id int64) (task.Task, error) {
	return s.db.GetTaskByID(ctx, id)
}

func (s *TaskService) ListTasks(ctx context.Context, userID int64, limit int) ([]task.Task, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}

	return s.db.ListTasks(ctx, userID, limit)
}

func (s *TaskService) UpdateTaskStatus(ctx context.Context, id int64) (task.Task, error) {
	return s.db.UpdateTaskStatus(ctx, id)
}

func (s *TaskService) DeleteTask(ctx context.Context, id int64) (task.Task, error) {
	return s.db.DeleteTask(ctx, id)
}
