package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"usersdb/internal/task"
	"usersdb/internal/user"

	"github.com/go-chi/chi/v5"
)

type UserService interface {
	CreateUser(ctx context.Context, input user.CreateUserInput) (user.User, error)
	GetUserByID(ctx context.Context, id int64) (user.User, error)
	ListUsers(ctx context.Context, limit int) ([]user.User, error)
}

type TaskService interface {
	CreateTask(ctx context.Context, input task.CreateTaskInput) (task.Task, error)
	GetTaskByID(ctx context.Context, id int64) (task.Task, error)
	ListTasks(ctx context.Context, userID int64, limit int) ([]task.Task, error)
	UpdateTaskStatus(ctx context.Context, id int64) (task.Task, error)
	DeleteTask(ctx context.Context, id int64) (task.Task, error)
}

type Handler struct {
	userService UserService
	taskService TaskService
	logger      *slog.Logger
}

func NewRouter(userService UserService, taskService TaskService, logger *slog.Logger) http.Handler {
	h := &Handler{userService: userService, taskService: taskService, logger: logger}
	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})

	router.Get("/health", h.health)

	router.Route("/api/v1/users", func(r chi.Router) {
		r.Get("/{id}", h.getUser)
		r.Post("/", h.createUser)
		r.Get("/", h.listUsers)
	})

	router.Route("/api/v1/tasks", func(r chi.Router) {
		r.Post("/", h.createTask)
		r.Get("/{id}", h.getTask)
		r.Get("/", h.listTasks)
		r.Patch("/{id}", h.updateTaskStatus)
		r.Delete("/{id}", h.deleteTask)
	})

	return router
}
