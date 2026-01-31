package server

import (
	"context"
	"high-perf-backend/internal/repository"
	"high-perf-backend/internal/workerpool"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// GracefulShutdown handles graceful shutdown of all services
func GracefulShutdown(
	httpServer *HTTPServer,
	grpcServer *GRPCServer,
	workerPool workerpool.WorkerPool,
	repo repository.Repository,
	errorLogger repository.ErrorLogger,
	shutdownTimeout time.Duration,
) {
	// Create channel to listen for interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Wait for interrupt signal
	sig := <-quit
	log.Printf("Received signal: %v. Starting graceful shutdown...", sig)

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	// Shutdown HTTP server
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	// Shutdown gRPC server
	if err := grpcServer.Shutdown(ctx); err != nil {
		log.Printf("gRPC server shutdown error: %v", err)
	}

	// Stop worker pool (drain tasks)
	log.Println("Draining worker pool...")
	if err := workerPool.Stop(ctx); err != nil {
		log.Printf("Worker pool shutdown error: %v", err)
	}

	// Close database connections
	log.Println("Closing database connections...")
	if err := repo.Close(); err != nil {
		log.Printf("Repository close error: %v", err)
	}
	if err := errorLogger.Close(); err != nil {
		log.Printf("Error logger close error: %v", err)
	}

	log.Println("Graceful shutdown completed")
}
