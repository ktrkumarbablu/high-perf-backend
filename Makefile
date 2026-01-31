.PHONY: help certs proto build run test clean docker-up docker-down

# Default target
help:
	@echo "Available targets:"
	@echo "  make certs        - Generate TLS certificates"
	@echo "  make proto        - Generate gRPC code from proto files"
	@echo "  make build        - Build the application"
	@echo "  make run          - Run the application"
	@echo "  make test         - Run tests"
	@echo "  make docker-up    - Start infrastructure (PostgreSQL, Kafka)"
	@echo "  make docker-down  - Stop infrastructure"
	@echo "  make clean        - Clean build artifacts"

# Certificate generation
EXPIRY_DAYS ?= 365
certs:
	@echo "Generating TLS certificates (valid for $(EXPIRY_DAYS) days)..."
	@mkdir -p certs
	@openssl req -x509 -newkey rsa:4096 -keyout certs/server.key -out certs/server.crt \
		-days $(EXPIRY_DAYS) -nodes -subj "/CN=localhost" \
		-addext "subjectAltName=DNS:localhost,IP:127.0.0.1"
	@echo "Certificates generated successfully in ./certs/"
	@echo "Certificate valid until: $$(date -v+$(EXPIRY_DAYS)d '+%Y-%m-%d' 2>/dev/null || date -d '+$(EXPIRY_DAYS) days' '+%Y-%m-%d' 2>/dev/null)"

# Generate gRPC code
proto:
	@echo "Generating gRPC code from proto files..."
	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pkg/proto/service.proto
	@echo "gRPC code generated successfully"

# Build the application
build:
	@echo "Building application..."
	@go build -o bin/server cmd/server/main.go
	@echo "Build complete: ./bin/server"

# Run the application
run:
	@echo "Running application..."
	@go run cmd/server/main.go

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Start infrastructure
docker-up:
	@echo "Starting infrastructure services..."
	@docker compose up -d
	@echo "Waiting for services to be healthy..."
	@sleep 10
	@docker compose ps

# Stop infrastructure
docker-down:
	@echo "Stopping infrastructure services..."
	@docker compose down


# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f certs/server.key certs/server.crt
	@echo "Clean complete"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies installed"
