package server

import (
	"context"
	"crypto/tls"
	"fmt"
	"high-perf-backend/internal/config"
	"high-perf-backend/internal/handler"
	pb "high-perf-backend/pkg/proto"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
)

// GRPCServer represents the gRPC server
type GRPCServer struct {
	server   *grpc.Server
	handler  *handler.GRPCHandler
	cfg      *config.Config
	listener net.Listener
}

// NewGRPCServer creates a new gRPC server with TLS
func NewGRPCServer(cfg *config.Config, grpcHandler *handler.GRPCHandler) (*GRPCServer, error) {
	// Load TLS credentials
	cert, err := tls.LoadX509KeyPair(cfg.TLS.CertFile, cfg.TLS.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load TLS certificates: %w", err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}

	creds := credentials.NewTLS(tlsConfig)

	// Create gRPC server with TLS
	server := grpc.NewServer(
		grpc.Creds(creds),
		grpc.UnaryInterceptor(loggingInterceptor),
	)

	// Register service
	pb.RegisterProcessServiceServer(server, grpcHandler)

	// Register reflection service for grpcurl
	reflection.Register(server)

	// Create listener
	addr := fmt.Sprintf(":%d", cfg.Server.GRPCPort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		// Check if address is in use, if so, try a random port
		log.Printf("Failed to bind to %s: %v. Retrying with random port...", addr, err)
		listener, err = net.Listen("tcp", ":0")
		if err != nil {
			return nil, fmt.Errorf("failed to create listener on random port: %w", err)
		}
		log.Printf("gRPC server failed to bind to configured port, using random port: %s", listener.Addr().String())
	}

	return &GRPCServer{
		server:   server,
		handler:  grpcHandler,
		cfg:      cfg,
		listener: listener,
	}, nil
}

// GetPort returns the actual port the server is listening on
func (s *GRPCServer) GetPort() int {
	return s.listener.Addr().(*net.TCPAddr).Port
}

// Start starts the gRPC server
func (s *GRPCServer) Start() error {
	log.Printf("Starting gRPC server on port %d", s.cfg.Server.GRPCPort)

	if err := s.server.Serve(s.listener); err != nil {
		return fmt.Errorf("failed to start gRPC server: %w", err)
	}
	return nil
}

// Shutdown gracefully shuts down the gRPC server
func (s *GRPCServer) Shutdown(ctx context.Context) error {
	log.Println("Shutting down gRPC server...")

	// Graceful stop with timeout
	stopped := make(chan struct{})
	go func() {
		s.server.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
		log.Println("gRPC server stopped gracefully")
	case <-ctx.Done():
		log.Println("gRPC server shutdown timeout, forcing stop")
		s.server.Stop()
	}

	return nil
}

// loggingInterceptor logs all gRPC requests
func loggingInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	log.Printf("gRPC call: %s", info.FullMethod)

	resp, err := handler(ctx, req)

	if err != nil {
		log.Printf("gRPC error: %s - %v", info.FullMethod, err)
	}

	return resp, err
}
