package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"usersdb/internal/user"

	"github.com/go-chi/chi/v5"
)

type UserService interface {
	Create(ctx context.Context, input user.CreateUserInput) (user.User, error)
	GetByID(ctx context.Context, id int64) (user.User, error)
	List(ctx context.Context, limit int) ([]user.User, error)
}

type Handler struct {
	service UserService
	logger  *slog.Logger
}

func NewRouter(service UserService, logger *slog.Logger) http.Handler {
	h := &Handler{service: service, logger: logger}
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

	return router
}
