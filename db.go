package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// ErrNotFound is returned when a todo does not exist.
var ErrNotFound = errors.New("not found")

// Store wraps the database handle and provides todo persistence.
type Store struct {
	db *sql.DB
}

// NewStore creates a Store backed by the given database handle.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

const todoColumns = `id, title, completed, created_at, updated_at`

// scanTodo scans a single row in column order into a Todo.
func scanTodo(s interface {
	Scan(dest ...any) error
}) (Todo, error) {
	var t Todo
	err := s.Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

// CreateTodo inserts a new todo and returns its generated id. It uses the
// two-step create pattern: INSERT ... RETURNING id to obtain the id, leaving
// the caller to SELECT the full row (see GetTodo) for the response body.
func (s *Store) CreateTodo(ctx context.Context, title string) (int, error) {
	var id int
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO todos (title) VALUES ($1) RETURNING id`, title,
	).Scan(&id)
	return id, err
}

// GetTodo returns the todo with the given id, or ErrNotFound.
func (s *Store) GetTodo(ctx context.Context, id int) (Todo, error) {
	t, err := scanTodo(s.db.QueryRowContext(ctx,
		`SELECT `+todoColumns+` FROM todos WHERE id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Todo{}, ErrNotFound
	}
	return t, err
}

// ListTodos returns all todos. It prepares the statement and runs it via the
// extended query protocol so the proxy sees a Parse/Bind/Execute exchange.
func (s *Store) ListTodos(ctx context.Context) ([]Todo, error) {
	stmt, err := s.db.PrepareContext(ctx, `SELECT `+todoColumns+` FROM todos`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.QueryContext(ctx)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	todos := []Todo{}
	for rows.Next() {
		t, err := scanTodo(rows)
		if err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, rows.Err()
}

// UpdateTodo applies a partial update, writing only the non-nil fields of req
// using direct column assignment (no COALESCE) so written values stay visible
// to the proxy. It uses Exec + RowsAffected rather than RETURNING; the caller
// SELECTs the fresh row afterwards. Returns ErrNotFound if no row matched.
func (s *Store) UpdateTodo(ctx context.Context, id int, req UpdateTodoRequest) error {
	var sets []string
	var args []any
	n := 1

	if req.Title != nil {
		sets = append(sets, fmt.Sprintf("title = $%d", n))
		args = append(args, *req.Title)
		n++
	}
	if req.Completed != nil {
		sets = append(sets, fmt.Sprintf("completed = $%d", n))
		args = append(args, *req.Completed)
		n++
	}
	if len(sets) == 0 {
		return errEmptyUpdate
	}
	sets = append(sets, "updated_at = NOW()")

	query := fmt.Sprintf("UPDATE todos SET %s WHERE id = $%d", strings.Join(sets, ", "), n)
	args = append(args, id)

	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteTodo removes the todo with the given id.
func (s *Store) DeleteTodo(ctx context.Context, id int) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM todos WHERE id = $1`, id)
	return err
}

// errEmptyUpdate signals that an update request contained no fields to write.
var errEmptyUpdate = errors.New("no fields to update")
