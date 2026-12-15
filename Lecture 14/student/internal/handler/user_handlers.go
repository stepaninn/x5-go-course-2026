package handler

import (
	"errors"
	"net/http"
	"strconv"
	"usersdb/internal/user"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var input user.CreateUserInput

	if err := decodeJSON(w, r, &input); err != nil {
		h.writeJSON(w, r, err.status, map[string]string{"error": err.message})
		return
	}
	if input.Email == "" || input.Name == "" {
		h.writeJSON(w, r, http.StatusBadRequest, map[string]string{"error": "email and name are required"})
		return
	}

	u, err := h.userService.CreateUser(r.Context(), input)

	switch {
	case errors.Is(err, user.ErrEmailTaken):
		h.writeJSON(w, r, http.StatusConflict, map[string]string{"error": "email already taken"})
		return
	case err != nil:
		h.writeJSON(w, r, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.writeJSON(w, r, http.StatusCreated, u)
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		h.writeJSON(w, r, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	u, err := h.userService.GetUserByID(r.Context(), id)
	switch {
	case errors.Is(err, user.ErrUserNotFound):
		h.writeJSON(w, r, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	case err != nil:
		h.writeJSON(w, r, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	h.writeJSON(w, r, http.StatusOK, u)
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 {
		h.writeJSON(w, r, http.StatusBadRequest, map[string]string{"error": "invalid limit"})
		return
	}

	users, err := h.userService.ListUsers(r.Context(), limit)
	if err != nil {
		h.writeJSON(w, r, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.writeJSON(w, r, http.StatusOK, users)
}
