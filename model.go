package main

// Todo is the API representation of a todo item. Timestamps are carried as
// strings so they survive scanning regardless of how the column type is
// reported on the wire, and are normalised to RFC3339 before responding.
type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// CreateTodoRequest is the body for POST /todos.
type CreateTodoRequest struct {
	Title string `json:"title"`
}

// UpdateTodoRequest is the body for PUT /todos/{id}. Fields are pointers so an
// omitted field (nil) is distinguishable from an explicit zero value, enabling
// partial updates: only non-nil fields are written.
type UpdateTodoRequest struct {
	Title     *string `json:"title"`
	Completed *bool   `json:"completed"`
}
