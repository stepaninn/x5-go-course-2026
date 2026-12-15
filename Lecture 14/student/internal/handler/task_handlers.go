package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"usersdb/internal/task"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	var input task.CreateTaskInput

	if err := decodeJSON(w, r, &input); err != nil {
		h.writeJSON(w, r, err.status, map[string]string{"error": err.message})
		return
	}
	if input.UserID <= 0 {
		h.writeJSON(w, r, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
		return
	}
	if strings.TrimSpace(input.Title) == "" {
		h.writeJSON(w, r, http.StatusBadRequest, map[string]string{"error": "title must be non empty"})
		return
	}

	t, err := h.taskService.CreateTask(r.Context(), input)
	switch {
	case errors.Is(err, task.ErrOwnerNotFound):
		h.writeJSON(w, r, http.StatusUnprocessableEntity, map[string]string{"error": "owner not found"})
		return
	case err != nil:
		h.writeJSON(w, r, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.writeJSON(w, r, http.StatusCreated, t)
}

func (h *Handler) getTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		h.writeJSON(w, r, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	t, err := h.taskService.GetTaskByID(r.Context(), id)
	switch {
	case errors.Is(err, task.ErrTaskNotFound):
		h.writeJSON(w, r, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	case err != nil:
		h.writeJSON(w, r, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.writeJSON(w, r, http.StatusOK, t)
}

func (h *Handler) listTasks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	userID, err := strconv.ParseInt(query.Get("user_id"), 10, 64)
	if err != nil || userID <= 0 {
		h.writeJSON(w, r, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	var limit int
	if query.Has("limit") {
		limit, err = strconv.Atoi(query.Get("limit"))
		if err != nil || limit <= 0 {
			h.writeJSON(w, r, http.StatusBadRequest, map[string]string{"error": "invalid limit"})
			return
		}
	}

	tasks, err := h.taskService.ListTasks(r.Context(), userID, limit)
	if err != nil {
		h.writeJSON(w, r, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.writeJSON(w, r, http.StatusOK, tasks)
}

func (h *Handler) updateTaskStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		h.writeJSON(w, r, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	t, err := h.taskService.UpdateTaskStatus(r.Context(), id)
	switch {
	case errors.Is(err, task.ErrTaskNotFound):
		h.writeJSON(w, r, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	case err != nil:
		h.writeJSON(w, r, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	h.writeJSON(w, r, http.StatusOK, t)
}

func (h *Handler) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		h.writeJSON(w, r, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	_, err = h.taskService.DeleteTask(r.Context(), id)
	switch {
	case errors.Is(err, task.ErrTaskNotFound):
		h.writeJSON(w, r, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	case err != nil:
		h.writeJSON(w, r, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
