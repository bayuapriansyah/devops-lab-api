package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthz(t *testing.T) {
	api := New()

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	api.Healthz(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d",
			http.StatusOK, rec.Code)
	}

	var response map[string]string

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("expected status ok, got %s", response["status"])
	}
}

func TestListTasksEmpty(t *testing.T) {
	api := New()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	rec := httptest.NewRecorder()

	api.ListTasks(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d",
			http.StatusOK, rec.Code)
	}

	var tasks []Task

	if err := json.NewDecoder(rec.Body).Decode(&tasks); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(tasks) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(tasks))
	}
}

func TestCreateTask(t *testing.T) {
	api := New()

	body := `{"title":"Learn Docker and CI/CD"}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/tasks",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	api.CreateTask(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d",
			http.StatusCreated, rec.Code)
	}

	var task Task

	if err := json.NewDecoder(rec.Body).Decode(&task); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if task.ID != 1 {
		t.Errorf("expected ID 1, got %d", task.ID)
	}

	if task.Title != "Learn Docker and CI/CD" {
		t.Errorf("unexpected title: %s", task.Title)
	}

	if task.Completed {
		t.Error("expected completed to be false")
	}

	if task.CreatedAt.IsZero() {
		t.Error("expected created_at to be set")
	}
}

func TestCreateTaskInvalidPayload(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "empty body",
			body: "",
		},
		{
			name: "invalid JSON",
			body: "{invalid",
		},
		{
			name: "missing title",
			body: `{}`,
		},
		{
			name: "empty title",
			body: `{"title":""}`,
		},
		{
			name: "whitespace title",
			body: `{"title":"   "}`,
		},
		{
			name: "title exceeds 200 characters",
			body: `{"title":"` + strings.Repeat("a", 201) + `"}`,
		},
		{
			name: "unknown field",
			body: `{"title":"Learn Go","extra":true}`,
		},
		{
			name: "multiple JSON objects",
			body: `{"title":"Task 1"} {"title":"Task 2"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := New()

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/tasks",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()

			api.CreateTask(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d",
					http.StatusBadRequest, rec.Code)
			}
		})
	}
}
