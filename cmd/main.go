package main

import (
	"context"
	"file_srv/internal/adapter"
	"file_srv/internal/handler"
	"file_srv/internal/usecase"
	"file_srv/pkg/logger"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	logger := logger.LoadLogger()

	repo := adapter.NewFileTaskRepository("./data", logger)

	usc := usecase.NewTaskUsecase(repo, "./downloads", logger)
	if err := usc.LoadAndResume(context.Background()); err != nil {
		logger.WithError(err).Fatal("Failed to resume tasks")
	}

	handler := handler.NewTaskHandler(*usc, logger)

	r := gin.Default()
	r.POST("/tasks", handler.CreateTask)
	r.GET("/tasks/:task_id", handler.GetTaskStatus)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		logger.Info("Starting server on :8080")
		if err := srv.ListenAndServe(); err != nil {
			log.Fatalf("Listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	defer usc.Shutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.WithError(err).Error("Server forced to shutdown")
	}
	logger.Info("Server exited")
}
