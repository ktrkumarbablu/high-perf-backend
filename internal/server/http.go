package server

import (
	"context"
	"crypto/tls"
	"fmt"
	"high-perf-backend/internal/config"
	"high-perf-backend/internal/handler"
	"high-perf-backend/internal/utils"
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

	// Initialize Middleware
	// We need JWTManager. It's not passed to NewHTTPServer currently.
	// We should probably pass it or extract it from BusinessService if we change the architecture,
	// BUT simplest is to pass JWTManager to NewHTTPServer constructor or create it here if config is available?
	// Config IS available.
	jwtManager := utils.NewJWTManager(&cfg.JWT)
	mw := handler.NewMiddleware(jwtManager)

	// Global Middleware
	router.Use(mw.SecurityHeadersMiddleware())

	// Register routes
	api := router.Group("/api")
	{
		// Public Routes - Rate Limited
		// 5 req/sec, burst 10
		public := api.Group("/", mw.RateLimitMiddleware(5, 10))
		{
			public.POST("/process", httpHandler.ProcessRequest)
			public.GET("/request/:id", httpHandler.GetRequestStatus)
			public.GET("/metrics", httpHandler.GetMetrics)
		}

		// API v1 grouping
		v1 := api.Group("/v1")
		{
			// Auth Routes - Rate Limited
			authHandler := handler.NewAuthHandler(httpHandler.GetService())
			auth := v1.Group("/auth", mw.RateLimitMiddleware(2, 5)) // Stricter limit for login
			{
				auth.POST("/signin", authHandler.SignIn)
				auth.POST("/signout", authHandler.SignOut) // SignOut usually requires auth, but sometimes loose
				auth.POST("/refresh", authHandler.RefreshToken)
			}

			// Audit Logs - Admin only
			auditGroup := v1.Group("/audit-logs")
			auditGroup.Use(mw.AuthMiddleware())
			auditGroup.Use(mw.RBACMiddleware(1)) // Admin only
			{
				auditGroup.GET("", authHandler.GetAuditLogs)
			}

			// Role Routes - Protected (Admin only)
			// Assuming AuthMiddleware sets context, RBAC checks it
			// 1 = Admin Role ID
			roleHandler := handler.NewRoleHandler(httpHandler.GetService())
			roles := v1.Group("/roles")
			roles.Use(mw.AuthMiddleware())  // require login
			roles.Use(mw.RBACMiddleware(1)) // require Admin
			{
				roles.POST("", roleHandler.CreateRole)
				roles.GET("", roleHandler.ListRoles)
				roles.GET("/:id", roleHandler.GetRole)
				roles.PUT("/:id", roleHandler.UpdateRole)
				roles.DELETE("/:id", roleHandler.DeleteRole)
			}

			// User Routes - Protected
			userHandler := handler.NewUserHandler(httpHandler.GetService())
			users := v1.Group("/users")

			// Public endpoint for signup?
			// Usually CreateUser is public for signup, Keycloak style.
			// But specific requirment might be Admin creates users.
			// Let's make CreateUser protected for Admin and List for Admin.
			// Getting own profile should be allowed.
			// For simplicity in this demo: Protect all, Admin only creates. via Repo/Seed.
			// NOTE: Previous manual verification used `curl` to create user.
			// If we protect it now, we need admin token.
			// Let's split CreateUser to be public (Signup) or Admin?
			// The seed creates Admin.
			// Let's Allow CreateUser to be public for Signup Demo.

			users.POST("", mw.RateLimitMiddleware(2, 5), userHandler.CreateUser) // Signup - Public

			// Protected User Routes
			protectedUsers := users.Group("/")
			protectedUsers.Use(mw.AuthMiddleware())
			{
				protectedUsers.GET("", mw.RBACMiddleware(1), userHandler.ListUsers) // Admin only
				protectedUsers.GET("/:id", userHandler.GetUser)                     // Any auth user (should check own ID logic in handler later)
				protectedUsers.PUT("/:id", userHandler.UpdateUser)
				protectedUsers.DELETE("/:id", mw.RBACMiddleware(1), userHandler.DeleteUser) // Admin only
			}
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
