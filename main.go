package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	_ "github.com/lib/pq"
)

const (
	pingMaxAttempts = 30
	pingRetryDelay  = time.Second
)

func main() {
	database, err := sql.Open("postgres", buildDSN())
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	waitForDB(database)

	store := NewStore(database)
	h := NewHandler(store)

	r := chi.NewRouter()
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Get("/todos", h.ListTodos)
	r.Post("/todos", h.CreateTodo)
	r.Get("/todos/{id}", h.GetTodo)
	r.Put("/todos/{id}", h.UpdateTodo)
	r.Delete("/todos/{id}", h.DeleteTodo)

	log.Println("todo-example listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

// buildDSN derives the Postgres connection string from the environment. A full
// DATABASE_URL (as injected by the test runner) takes precedence; otherwise the
// individual DB_* variables are assembled into a key/value DSN.
func buildDSN() string {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		return url
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = os.Getenv("DB_USERNAME")
	}
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"),
		user, os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"),
	)
}

// waitForDB pings the database, retrying so the service does not crash while
// Postgres is still initialising. It fatals only after all attempts fail.
func waitForDB(database *sql.DB) {
	for attempt := 1; attempt <= pingMaxAttempts; attempt++ {
		if err := database.Ping(); err != nil {
			log.Printf("waiting for database (attempt %d/%d): %v", attempt, pingMaxAttempts, err)
			time.Sleep(pingRetryDelay)
			continue
		}
		log.Printf("database ready after %d attempt(s)", attempt)
		return
	}
	log.Fatalf("database not reachable after %d attempts", pingMaxAttempts)
}
