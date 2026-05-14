package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type app struct {
	db *sql.DB
}

type todo struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"createdAt"`
}

type createTodoRequest struct {
	Title string `json:"title"`
}

type updateTodoRequest struct {
	Completed bool `json:"completed"`
}

func main() {
	port := getenv("PORT", "8080")
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := connectWithRetry(dsn, 15)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := initDB(db); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	a := &app{db: db}
	r := chi.NewRouter()
	r.Use(corsMiddleware(getenv("FRONTEND_ORIGIN", "*")))

	r.Get("/api/health", a.health)
	r.Get("/api/todos", a.listTodos)
	r.Post("/api/todos", a.createTodo)
	r.Patch("/api/todos/{id}", a.updateTodo)
	r.Delete("/api/todos/{id}", a.deleteTodo)

	log.Printf("server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}

func connectWithRetry(dsn string, attempts int) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 1; i <= attempts; i++ {
		db, err = sql.Open("pgx", dsn)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			err = db.PingContext(ctx)
			cancel()
			if err == nil {
				return db, nil
			}
		}

		if db != nil {
			_ = db.Close()
		}

		time.Sleep(2 * time.Second)
	}

	return nil, err
}

func initDB(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS todos (
		id BIGSERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		completed BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`

	_, err := db.Exec(query)
	return err
}

func (a *app) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *app) listTodos(w http.ResponseWriter, _ *http.Request) {
	rows, err := a.db.Query(`
		SELECT id, title, completed, created_at
		FROM todos
		ORDER BY id DESC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch todos")
		return
	}
	defer rows.Close()

	items := make([]todo, 0)
	for rows.Next() {
		var t todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to parse todo")
			return
		}
		items = append(items, t)
	}

	writeJSON(w, http.StatusOK, items)
}

func (a *app) createTodo(w http.ResponseWriter, r *http.Request) {
	var req createTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	var t todo
	err := a.db.QueryRow(`
		INSERT INTO todos (title)
		VALUES ($1)
		RETURNING id, title, completed, created_at
	`, req.Title).Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create todo")
		return
	}

	writeJSON(w, http.StatusCreated, t)
}

func (a *app) updateTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid todo id")
		return
	}

	var req updateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	res, err := a.db.Exec(`UPDATE todos SET completed = $1 WHERE id = $2`, req.Completed, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update todo")
		return
	}

	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "todo not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"id": id, "completed": req.Completed})
}

func (a *app) deleteTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid todo id")
		return
	}

	res, err := a.db.Exec(`DELETE FROM todos WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete todo")
		return
	}

	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "todo not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func corsMiddleware(origin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if origin == "*" {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

var _ = errors.New
