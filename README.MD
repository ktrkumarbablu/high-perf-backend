# High-Performance Backend Service

A production-grade Go backend service featuring HTTP/2, gRPC, dynamic worker pools with auto-scaling, Kafka integration, and graceful shutdown capabilities.

## Features

- **Dual Protocol Support**: HTTP/2 (via Gin) and gRPC services running concurrently
- **Dynamic Worker Pools**: Switchable between memory-based and Kafka-based worker pools
- **Auto-Scaling**: Automatic worker pool scaling based on load (queue depth/consumer lag)
- **Load Balancing**: Intelligent worker management - scale up on high load, scale down on low load
- **PostgreSQL Integration**: GORM-based repository pattern with separate databases for app data and error logs
- **Kafka Support**: Full Kafka integration with dead letter queue for failed messages
- **TLS/HTTPS**: Configurable TLS certificates with customizable expiry dates
- **Graceful Shutdown**: Proper cleanup of all resources on shutdown
- **Error Logging**: Comprehensive error tracking in separate database
- **Health Checks**: Built-in health check endpoints

## Architecture

```
┌─────────────┐         ┌─────────────┐
│   HTTP/2    │         │    gRPC     │
│  (Port 8443)│         │ (Port 8092) │
└──────┬──────┘         └──────┬──────┘
       │                       │
       └───────────┬───────────┘
                   │
            ┌──────▼──────┐
            │   Handlers  │
            └──────┬──────┘
                   │
            ┌──────▼──────┐
            │   Service   │
            │    Layer    │
            └──────┬──────┘
                   │
       ┌───────────┴───────────┐
       │                       │
┌──────▼──────┐         ┌──────▼──────┐
│ Worker Pool │         │ Repository  │
│  (Memory/   │         │   (GORM)    │
│   Kafka)    │         └──────┬──────┘
└──────┬──────┘                │
       │                ┌──────▼──────┐
       │                │ PostgreSQL  │
       │                │ (Port 5437) │
       │                │  - app_db   │
       │                │  - error_db │
       │                └─────────────┘
       │
┌──────▼──────┐
│    Kafka    │
│ (Port 9092) │
│  - Tasks    │
│  - DLQ      │
└─────────────┘
```

## Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- OpenSSL (for certificate generation)
- Protocol Buffers compiler (`protoc`) with Go plugins

### Install Protocol Buffers

```bash
# macOS
brew install protobuf

# Install Go plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## Quick Start

### 1. Clone and Setup

```bash
cd /Volumes/Software/Praticise/Go/high-perf-backend
```

### 2. Install Dependencies

```bash
make deps
```

### 3. Generate TLS Certificates

Generate certificates with default 365-day expiry:

```bash
make certs
```

Or specify custom expiry (e.g., 730 days = 2 years):

```bash
make certs EXPIRY_DAYS=730
```

The certificates will be created in the `./certs/` directory:
- `server.crt` - TLS certificate
- `server.key` - Private key

### 4. Generate gRPC Code

```bash
make proto
```

### 5. Start Infrastructure

Start PostgreSQL and Kafka using Docker Compose:

```bash
make docker-up
```

This will start:
- **PostgreSQL** on port 5437 with two databases:
  - `app_db` - Application data
  - `error_log_db` - Error logging
- **Kafka** on port 9092
- **Zookeeper** on port 2181

Verify services are running:

```bash
docker-compose ps
```

### 6. Configure the Application

Edit `config/config.yaml` to customize settings:

```yaml
worker_pool:
  use_kafka: false  # Set to true to use Kafka, false for memory-based pool
  min_workers: 2
  max_workers: 20
  scale_up_threshold: 0.8    # Scale up when queue is 80% full
  scale_down_threshold: 0.2  # Scale down when queue is 20% full
  
tls:
  cert_file: ./certs/server.crt
  key_file: ./certs/server.key
  cert_expiry_days: 365
```

### 7. Run the Application

```bash
make run
```

Or build and run:

```bash
make build
./bin/server
```

The application will start:
- HTTP/2 server on `https://localhost:8443`
- gRPC server on `localhost:8092`

## API Documentation

### HTTP/2 Endpoints

#### 1. Process Request

Submit a request for processing:

```bash
curl -k -X POST https://localhost:8443/api/process \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "data": "Sample data to process"
  }'
```

Response:
```json
{
  "success": true,
  "message": "Request submitted successfully",
  "data": {
    "id": 1,
    "user_id": "user123",
    "data": "Sample data to process",
    "status": "pending",
    "created_at": "2026-01-31T14:30:00Z"
  }
}
```

#### 2. Get Request Status

Check the status of a request:

```bash
curl -k https://localhost:8443/api/request/1
```

Response:
```json
{
  "success": true,
  "message": "Request retrieved successfully",
  "data": {
    "id": 1,
    "user_id": "user123",
    "status": "completed",
    "result": "Processed data: Sample data to process"
  }
}
```

#### 3. Get Metrics

View worker pool metrics:

```bash
curl -k https://localhost:8443/api/metrics
```

Response:
```json
{
  "success": true,
  "data": {
    "active_workers": 5,
    "queue_size": 23,
    "queue_capacity": 1000,
    "total_tasks": 150,
    "failed_tasks": 2
  }
}
```

#### 4. Health Check

```bash
curl -k https://localhost:8443/health
```

### Authentication API (v1)

Base URL: `https://localhost:8443/api/v1/auth`

#### 1. Sign In

Authenticate a user and receive Access and Refresh tokens.

```bash
curl -k -X POST https://localhost:8443/api/v1/auth/signin \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "secret"
  }'
```

Response:
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "access_token": "eyJhbGciOiJIUz...",
    "refresh_token": "c383c2a2-...",
    "expires_in": 900,
    "token_type": "Bearer"
  }
}
```

#### 2. Sign Out

Invalidate the current session (Access Token required).

```bash
curl -k -X POST https://localhost:8443/api/v1/auth/signout \
  -H "Authorization: Bearer <access_token>"
```

Response:
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

### Audit Logs API (v1)

Base URL: `https://localhost:8443/api/v1/audit-logs`

#### 1. List Audit Logs (Admin Only)

Get a paginated list of authentication events.

```bash
curl -k https://localhost:8443/api/v1/audit-logs \
  -H "Authorization: Bearer <admin_access_token>"
```

Response:
```json
{
  "success": true,
  "message": "Audit logs retrieved successfully",
  "data": [
    {
      "id": 8,
      "user_id": 12,
      "action": "LOGIN",
      "ip_address": "::1",
      "user_agent": "curl/8.7.1",
      "details": "Successful login",
      "created_at": "2026-01-31T22:13:39.647412+05:30"
    }
  ]
}
```

### Role Management API (v1)

Base URL: `https://localhost:8443/api/v1/roles`

#### 1. Create Role

Create a new user role.

```bash
curl -k -X POST https://localhost:8443/api/v1/roles \
  -H "Content-Type: application/json" \
  -d '{
    "role_name": "Editor",
    "role_description": "Content Editor",
    "is_active": true
  }'
```

Response:
```json
{
  "success": true,
  "message": "Role created successfully",
  "data": {
    "role_id": 1,
    "role_name": "Editor",
    "role_description": "Content Editor",
    "is_active": true,
    "created_date": "2026-01-31T20:00:00Z",
    "updated_time": "2026-01-31T20:00:00Z"
  }
}
```

#### 2. List Roles

Get a paginated list of all roles.

```bash
curl -k "https://localhost:8443/api/v1/roles?limit=10&offset=0"
```

Response:
```json
{
  "success": true,
  "message": "Roles retrieved successfully",
  "data": [
    {
      "role_id": 1,
      "role_name": "Admin",
      "role_description": "Default Administrator Role",
      "is_active": true,
      "created_date": "2026-01-31T20:00:00Z",
      "updated_time": "2026-01-31T20:00:00Z"
    }
  ]
}
```

#### 3. Get Role

Get details of a specific role by ID.

```bash
curl -k https://localhost:8443/api/v1/roles/1
```

Response:
```json
{
  "success": true,
  "message": "Role retrieved successfully",
  "data": {
    "role_id": 1,
    "role_name": "Admin",
    "role_description": "Default Administrator Role",
    "is_active": true,
    "created_date": "2026-01-31T20:00:00Z",
    "updated_time": "2026-01-31T20:00:00Z"
  }
}
```

#### 4. Update Role

Update an existing role.

```bash
curl -k -X PUT https://localhost:8443/api/v1/roles/1 \
  -H "Content-Type: application/json" \
  -d '{
    "role_name": "Super Admin",
    "role_description": "Updated Description",
    "is_active": true
  }'
```

Response:
```json
{
  "success": true,
  "message": "Role updated successfully",
  "data": {
    "role_id": 1,
    "role_name": "Super Admin",
    "role_description": "Updated Description",
    "is_active": true,
    "created_date": "2026-01-31T20:00:00Z",
    "updated_time": "2026-01-31T20:05:00Z"
  }
}
```

#### 5. Delete Role

Delete a role by ID.

```bash
curl -k -X DELETE https://localhost:8443/api/v1/roles/1
```

Response:
```json
{
  "success": true,
  "message": "Role deleted successfully",
  "data": null
}
```

### User Management API (v1)

Base URL: `https://localhost:8443/api/v1/users`

#### 1. Create User

Create a new user.

```bash
curl -k -X POST https://localhost:8443/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newuser@example.com",
    "role_id": 2,
    "password": "password123",
    "first_name": "New",
    "last_name": "User",
    "address": "123 Main St"
  }'
```

Response:
```json
{
  "success": true,
  "message": "User created successfully",
  "data": {
    "user_id": 4,
    "email": "newuser@example.com",
    "role_id": 2,
    "is_active": true,
    "created_at": "2026-01-31T20:40:53Z"
  }
}
```

#### 2. List Users

Get a paginated list of all users.

```bash
curl -k "https://localhost:8443/api/v1/users?limit=10&offset=0"
```

#### 3. Get User

Get details of a specific user by ID.

```bash
curl -k https://localhost:8443/api/v1/users/4
```

#### 4. Update User

Update an existing user.

```bash
curl -k -X PUT https://localhost:8443/api/v1/users/4 \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Updated",
    "last_name": "Name"
  }'
```

#### 5. Delete User

Delete a user by ID.

```bash
curl -k -X DELETE https://localhost:8443/api/v1/users/4
```

### gRPC Endpoints

Use `grpcurl` to test gRPC endpoints:

```bash
# List services
grpcurl -insecure localhost:8092 list

# Process request
grpcurl -insecure -d '{"user_id": "user123", "data": "test"}' \
  localhost:8092 proto.ProcessService/ProcessRequest

# Get request status
grpcurl -insecure -d '{"request_id": 1}' \
  localhost:8092 proto.ProcessService/GetRequestStatus

# Health check
grpcurl -insecure localhost:8092 proto.ProcessService/HealthCheck

# Create User
grpcurl -insecure -d '{"email": "grpc@example.com", "role_id": 2, "password": "pass", "first_name": "gRPC", "last_name": "User"}' \
  localhost:8092 proto.ProcessService/CreateUser

# Get User
grpcurl -insecure -d '{"user_id": 1}' \
  localhost:8092 proto.ProcessService/GetUser
```

## Configuration Guide

### Worker Pool Modes

#### Memory-Based Pool (Default)

```yaml
worker_pool:
  use_kafka: false
  queue_size: 1000
```

- Uses in-memory channels
- Fast and lightweight
- Suitable for single-instance deployments
- Auto-scales based on queue depth

#### Kafka-Based Pool

```yaml
worker_pool:
  use_kafka: true
```

- Uses Kafka for task distribution
- Supports distributed processing
- Includes dead letter queue
- Auto-scales based on consumer lag

### Auto-Scaling Configuration

```yaml
worker_pool:
  min_workers: 2          # Minimum workers (always running)
  max_workers: 20         # Maximum workers (scale limit)
  scale_up_threshold: 0.8 # Scale up when 80% full
  scale_down_threshold: 0.2 # Scale down when 20% full
  scale_interval: 10s     # Check every 10 seconds
```

**Scaling Behavior:**
- Scales up by 25% when threshold exceeded
- Scales down by 25% when below threshold
- Respects min/max worker limits

### Database Configuration

```yaml
database:
  host: localhost
  port: 5437
  app_database: app_db
  error_database: error_log_db
  username: postgres
  password: postgres
```

Both databases run on the same PostgreSQL instance (port 5437).

### TLS Configuration

```yaml
tls:
  cert_file: ./certs/server.crt
  key_file: ./certs/server.key
  cert_expiry_days: 365
```

## Testing

### Test Worker Pool Auto-Scaling

1. Start with memory pool (use_kafka: false)
2. Send multiple requests to observe scaling:

```bash
# Send 100 requests
for i in {1..100}; do
  curl -k -X POST https://localhost:8443/api/process \
    -H "Content-Type: application/json" \
    -d "{\"user_id\": \"user$i\", \"data\": \"test data $i\"}" &
done
```

3. Monitor logs to see worker scaling events
4. Check metrics: `curl -k https://localhost:8443/api/metrics`

### Test Kafka Integration

1. Set `use_kafka: true` in config
2. Restart application
3. Send requests and verify Kafka topics:

```bash
# List Kafka topics
docker exec -it high-perf-kafka kafka-topics --list --bootstrap-server localhost:9092

# View messages in worker-tasks topic
docker exec -it high-perf-kafka kafka-console-consumer \
  --bootstrap-server localhost:9092 \
  --topic worker-tasks --from-beginning
```

### Test Graceful Shutdown

1. Start application
2. Send some requests
3. Send SIGTERM: `Ctrl+C` or `kill -TERM <pid>`
4. Observe logs showing:
   - Servers stopping
   - Worker pool draining
   - Database connections closing

## Error Handling

All errors are logged to the `error_log_db` database. Failed requests return:

```json
{
  "success": false,
  "message": "unable to process your request",
  "error": "error details"
}
```

View error logs:

```bash
# Connect to error database
docker exec -it high-perf-postgres psql -U postgres -d error_log_db

# Query errors
SELECT * FROM error_logs ORDER BY created_at DESC LIMIT 10;
```

## Troubleshooting

### PostgreSQL Connection Issues

```bash
# Check PostgreSQL is running
docker-compose ps postgres

# Test connection
docker exec -it high-perf-postgres psql -U postgres -c "SELECT 1"

# View logs
docker-compose logs postgres
```

### Kafka Connection Issues

```bash
# Check Kafka is running
docker-compose ps kafka

# View Kafka logs
docker-compose logs kafka

# Test Kafka connectivity
docker exec -it high-perf-kafka kafka-broker-api-versions --bootstrap-server localhost:9092
```

### Certificate Issues

If you get certificate errors, regenerate certificates:

```bash
make clean
make certs
```

### Port Already in Use

If ports 8443, 8092, or 5437 are in use, modify `config/config.yaml`:

```yaml
server:
  http_port: 8444  # Change to available port
  grpc_port: 9091  # Change to available port
```

## Development

### Project Structure

```
high-perf-backend/
├── cmd/server/           # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── server/          # HTTP/gRPC servers
│   ├── handler/         # Request handlers
│   ├── service/         # Business logic
│   ├── repository/      # Data access layer
│   ├── workerpool/      # Worker pool implementations
│   └── models/          # Data models
├── pkg/proto/           # Protocol buffer definitions
├── config/              # Configuration files
├── certs/               # TLS certificates
├── scripts/             # Database initialization
└── docker-compose.yml   # Infrastructure setup
```

### Running Tests

```bash
make test
```

### Building for Production

```bash
make build
./bin/server -config /path/to/production/config.yaml
```

## Cleanup

Stop and remove all infrastructure:

```bash
make docker-down
docker-compose down -v  # Remove volumes as well
```

## License

MIT License

## Support

For issues or questions, please check the logs and error database first. Common issues are documented in the Troubleshooting section.
