package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

type API struct {
	mu     sync.RWMutex
	tasks  []Task
	nextID int
}

func New() *API {
	return &API{
		tasks:  make([]Task, 0),
		nextID: 1,
	}
}

func (a *API) Healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (a *API) ListTasks(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	writeJSON(w, http.StatusOK, a.tasks)
}

func (a *API) CreateTask(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var request struct {
		Title string `json:"title"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "request must contain one JSON object")
		return
	}

	title := strings.TrimSpace(request.Title)

	if title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	if utf8.RuneCountInString(title) > 200 {
		writeError(w, http.StatusBadRequest, "title must not exceed 200 characters")
		return
	}

	a.mu.Lock()

	task := Task{
		ID:        a.nextID,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now().UTC(),
	}

	a.nextID++
	a.tasks = append(a.tasks, task)

	a.mu.Unlock()

	writeJSON(w, http.StatusCreated, task)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}
