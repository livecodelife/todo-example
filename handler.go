package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// Handler holds the dependencies for the HTTP handlers.
type Handler struct {
	store *Store
}

// NewHandler creates a Handler backed by the given store.
func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

// formatTime normalises a Postgres timestamp string to RFC3339. If the value
// is not in a recognised layout it is returned unchanged.
func formatTime(s string) string {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999-07",
		"2006-01-02 15:04:05-07",
		"2006-01-02 15:04:05.999999",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	return s
}

// writeTodo normalises timestamps and writes the todo as JSON with the status.
func (h *Handler) writeTodo(w http.ResponseWriter, status int, t Todo) {
	t.CreatedAt = formatTime(t.CreatedAt)
	t.UpdatedAt = formatTime(t.UpdatedAt)
	writeJSON(w, status, t)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) idParam(r *http.Request) (int, error) {
	return strconv.Atoi(chi.URLParam(r, "id"))
}

// CreateTodo handles POST /todos.
func (h *Handler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	id, err := h.store.CreateTodo(r.Context(), req.Title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	todo, err := h.store.GetTodo(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.writeTodo(w, http.StatusCreated, todo)
}

// ListTodos handles GET /todos.
func (h *Handler) ListTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.store.ListTodos(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for i := range todos {
		todos[i].CreatedAt = formatTime(todos[i].CreatedAt)
		todos[i].UpdatedAt = formatTime(todos[i].UpdatedAt)
	}
	writeJSON(w, http.StatusOK, todos)
}

// GetTodo handles GET /todos/{id}.
func (h *Handler) GetTodo(w http.ResponseWriter, r *http.Request) {
	id, err := h.idParam(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	todo, err := h.store.GetTodo(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "todo not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.writeTodo(w, http.StatusOK, todo)
}

// UpdateTodo handles PUT /todos/{id}, supporting partial updates.
func (h *Handler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	id, err := h.idParam(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var req UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Title == nil && req.Completed == nil {
		http.Error(w, "at least one field is required", http.StatusBadRequest)
		return
	}

	err = h.store.UpdateTodo(r.Context(), id, req)
	if errors.Is(err, ErrNotFound) {
		http.Error(w, "todo not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	todo, err := h.store.GetTodo(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.writeTodo(w, http.StatusOK, todo)
}

// DeleteTodo handles DELETE /todos/{id}.
func (h *Handler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	id, err := h.idParam(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteTodo(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
