package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"math-platform/internal/app"
	"math-platform/internal/logger"
	"math-platform/internal/router"
)

func main() {
	application, err := app.New("./config.json")
	if err != nil {
		log.Fatal("failed to init app:", err)
	}

	r := router.SetupRouter(application)

	srv := &http.Server{
		Addr:    application.Config.AppParams.Port,
		Handler: r,
	}

	go func() {
		logger.Slog(nil, slog.LevelInfo, "starting server", "port", application.Config.AppParams.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("failed to start server:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Slog(nil, slog.LevelInfo, "shutting down server...")

	// Даём 5 секунд на завершение текущих запросов
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Slog(nil, slog.LevelError, "server forced to shutdown", "error", err)
	}

	// Закрываем соединение с БД
	if err := application.Close(); err != nil {
		logger.Slog(nil, slog.LevelError, "failed to close database", "error", err)
	}

	logger.Slog(nil, slog.LevelInfo, "server stopped gracefully")
}
