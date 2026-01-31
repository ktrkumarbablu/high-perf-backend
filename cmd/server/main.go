package main

import (
	"context"
	"flag"
	"high-perf-backend/internal/config"
	"high-perf-backend/internal/handler"
	"high-perf-backend/internal/repository"
	"high-perf-backend/internal/server"
	"high-perf-backend/internal/service"
	"high-perf-backend/internal/utils"
	"high-perf-backend/internal/workerpool"
	"log"
	"sync"
	"time"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", "./config/config.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Configuration loaded successfully")
	log.Printf("Worker pool mode: %s", getPoolMode(cfg.WorkerPool.UseKafka))

	// Initialize application repository
	repo, err := repository.NewPostgresRepository(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize application repository: %v", err)
	}
	log.Println("Application repository initialized")

	// Seed default data
	if err := repo.SeedDefaultRoles(context.Background()); err != nil {
		log.Printf("Failed to seed default roles: %v", err)
	} else {
		log.Println("Default roles seeded (if they didn't exist)")
	}

	if err := repo.SeedDefaultUsers(context.Background()); err != nil {
		log.Printf("Failed to seed default users: %v", err)
	} else {
		log.Println("Default users seeded (if they didn't exist)")
	}

	// Initialize error logger
	errorLogger, err := repository.NewErrorLogger(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize error logger: %v", err)
	}
	log.Println("Error logger initialized")

	// Initialize worker pool based on configuration
	var pool workerpool.WorkerPool
	if cfg.WorkerPool.UseKafka {
		pool, err = workerpool.NewKafkaPool(&cfg.WorkerPool, &cfg.Kafka, repo, errorLogger)
		if err != nil {
			log.Fatalf("Failed to initialize Kafka worker pool: %v", err)
		}
		log.Println("Kafka-based worker pool initialized")

		// Start dead letter queue handler
		dlqHandler, err := workerpool.NewDeadLetterQueueHandler(&cfg.Kafka, errorLogger)
		if err != nil {
			log.Printf("Warning: Failed to initialize DLQ handler: %v", err)
		} else {
			go func() {
				if err := dlqHandler.Start(context.Background()); err != nil {
					log.Printf("DLQ handler error: %v", err)
				}
			}()
			log.Println("Dead letter queue handler started")
		}
	} else {
		pool = workerpool.NewMemoryPool(&cfg.WorkerPool, repo, errorLogger)
		log.Println("Memory-based worker pool initialized")
	}

	// Start worker pool
	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		log.Fatalf("Failed to start worker pool: %v", err)
	}
	log.Println("Worker pool started")

	// Initialize JWT Manager
	jwtManager := utils.NewJWTManager(&cfg.JWT)

	// Initialize business service
	businessService := service.NewBusinessService(repo, errorLogger, pool, jwtManager, &cfg.Auth)
	log.Println("Business service initialized")

	// Initialize handlers
	httpHandler := handler.NewHTTPHandler(businessService, errorLogger)
	grpcHandler := handler.NewGRPCHandler(businessService, errorLogger)
	log.Println("Handlers initialized")

	// Initialize servers
	httpServer := server.NewHTTPServer(cfg, httpHandler)
	grpcServer, err := server.NewGRPCServer(cfg, grpcHandler)
	if err != nil {
		log.Fatalf("Failed to initialize gRPC server: %v", err)
	}
	log.Println("Servers initialized")

	// Start servers in goroutines
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := httpServer.Start(); err != nil {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := grpcServer.Start(); err != nil {
			log.Printf("gRPC server error: %v", err)
		}
	}()

	// Give servers a moment to start and bind ports
	time.Sleep(1 * time.Second)

	log.Println("All services started successfully")
	log.Printf("HTTP/2 server listening on https://localhost:%d", httpServer.GetPort())
	log.Printf("gRPC server listening on localhost:%d", grpcServer.GetPort())

	// Setup graceful shutdown
	server.GracefulShutdown(httpServer, grpcServer, pool, repo, errorLogger, cfg.Server.ShutdownTimeout)

	// Wait for servers to finish
	wg.Wait()
	log.Println("Application terminated")
}

func getPoolMode(useKafka bool) string {
	if useKafka {
		return "Kafka"
	}
	return "Memory"
}
