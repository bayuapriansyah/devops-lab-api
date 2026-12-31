package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bayuapriansyah/devops-lab-api/internal/config"
	"github.com/bayuapriansyah/devops-lab-api/internal/handler"
	"github.com/bayuapriansyah/devops-lab-api/internal/server"
)

func main() {
	logger := log.New(
		os.Stdout,
		"api ",
		log.LstdFlags|log.LUTC,
	)

	cfg := config.Load()

	api := handler.New()
	httpServer := server.New(cfg.Port, api)

	serverErrors := make(chan error, 1)

	go func() {
		logger.Printf("server listening on :%s", cfg.Port)

		if err := httpServer.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case err := <-serverErrors:
		logger.Fatalf("server failed: %v", err)

	case <-ctx.Done():
		logger.Println("shutdown signal received")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			logger.Fatalf("graceful shutdown failed: %v", err)
		}

		logger.Println("server stopped")
	}
}
