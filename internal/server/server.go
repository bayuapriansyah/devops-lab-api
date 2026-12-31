package server

import (
	"net/http"
	"time"

	"github.com/bayuapriansyah/devops-lab-api/internal/handler"
)

func New(port string, api *handler.API) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", api.Healthz)
	mux.HandleFunc("GET /api/v1/tasks", api.ListTasks)
	mux.HandleFunc("POST /api/v1/tasks", api.CreateTask)

	return &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
