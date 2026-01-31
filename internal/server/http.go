package server

import (
	"context"
	"crypto/tls"
	"fmt"
	"high-perf-backend/internal/config"
	"high-perf-backend/internal/handler"
	"log"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/net/http2"
)

// HTTPServer represents the HTTP/2 server
type HTTPServer struct {
	server  *http.Server
	handler *handler.HTTPHandler
	cfg     *config.Config
}

// NewHTTPServer creates a new HTTP/2 server with TLS
func NewHTTPServer(cfg *config.Config, httpHandler *handler.HTTPHandler) *HTTPServer {
	// Set Gin mode
	if cfg.Logging.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// Register routes
	api := router.Group("/api")
	{
		api.POST("/process", httpHandler.ProcessRequest)
		api.GET("/request/:id", httpHandler.GetRequestStatus)
		api.GET("/metrics", httpHandler.GetMetrics)
	}

	// API v1 grouping
	v1 := api.Group("/v1")
	{
		roleHandler := handler.NewRoleHandler(httpHandler.GetService())
		roles := v1.Group("/roles")
		{
			roles.POST("", roleHandler.CreateRole)
			roles.GET("", roleHandler.ListRoles)
			roles.GET("/:id", roleHandler.GetRole)
			roles.PUT("/:id", roleHandler.UpdateRole)
			roles.DELETE("/:id", roleHandler.DeleteRole)
		}

		userHandler := handler.NewUserHandler(httpHandler.GetService())
		users := v1.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("", userHandler.ListUsers)
			users.GET("/:id", userHandler.GetUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}

	router.GET("/health", httpHandler.HealthCheck)

	// Create TLS config for HTTP/2
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
		NextProtos: []string{"h2", "http/1.1"},
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.HTTPPort),
		Handler:      router,
		TLSConfig:    tlsConfig,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Enable HTTP/2
	if err := http2.ConfigureServer(server, &http2.Server{}); err != nil {
		log.Printf("Failed to configure HTTP/2: %v", err)
	}

	return &HTTPServer{
		server:  server,
		handler: httpHandler,
		cfg:     cfg,
	}
}

// Start starts the HTTP server
func (s *HTTPServer) Start() error {
	addr := s.server.Addr
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("Failed to bind to %s: %v. Retrying with random port...", addr, err)
		listener, err = net.Listen("tcp", ":0")
		if err != nil {
			return fmt.Errorf("failed to create listener on random port: %w", err)
		}

		// Update server address to actual address
		s.server.Addr = listener.Addr().String()
		log.Printf("HTTP server failed to bind to configured port, using random port: %s", s.server.Addr)
	}

	log.Printf("Starting HTTP/2 server on %s", s.server.Addr)

	if err := s.server.ServeTLS(listener, s.cfg.TLS.CertFile, s.cfg.TLS.KeyFile); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}
	return nil
}

// GetPort returns the actual port the server is listening on
func (s *HTTPServer) GetPort() int {
	_, portStr, _ := net.SplitHostPort(s.server.Addr)
	var port int
	fmt.Sscanf(portStr, "%d", &port)
	return port
}

// Shutdown gracefully shuts down the HTTP server
func (s *HTTPServer) Shutdown(ctx context.Context) error {
	log.Println("Shutting down HTTP server...")

	shutdownCtx, cancel := context.WithTimeout(ctx, s.cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := s.server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("HTTP server shutdown error: %w", err)
	}

	log.Println("HTTP server stopped")
	return nil
}
