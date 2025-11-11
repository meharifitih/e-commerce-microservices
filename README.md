# E-Commerce Microservices

A microservices-based e-commerce platform built with Go, gRPC, PostgreSQL, and Kafka.

## Overview

This project implements a distributed e-commerce system using microservices architecture. Currently includes:
- **Account Service**: User authentication and account management
- **Product Service**: Product catalog management (in development)
- **Event-Driven Architecture**: Kafka integration for asynchronous communication

## Architecture

- **Account Service**: gRPC-based microservice for user registration, authentication, and account management
- **Product Service**: gRPC-based microservice for product CRUD operations (in development)
- **Shared Packages**: Common utilities for authentication, cryptography, middleware, and Kafka messaging
- **gRPC Communication**: Inter-service communication via gRPC
- **Kafka**: Event streaming for asynchronous communication and event sourcing

## Tech Stack

- **Go 1.24+**
- **gRPC** - Service communication
- **GORM** - ORM for database operations
- **PostgreSQL** - Primary database
- **JWT** - Authentication tokens
- **Gin** - HTTP framework (for middleware)
- **Kafka** - Event streaming and messaging
- **Docker** - Containerization

## Prerequisites

- Go 1.24 or higher
- PostgreSQL database
- Docker and Docker Compose (for containerized deployment)
- Protocol Buffers compiler (`protoc`)
- Go plugins for protoc:
  ```bash
  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
  ```

## Project Structure

```
e-commerce-microservices/
├── account/                 # Account microservice
│   ├── client/             # gRPC client for account service
│   ├── cmd/account/        # Service entry point
│   ├── config/             # Configuration management
│   ├── internal/           # Service implementation
│   │   ├── repository.go   # Data access layer
│   │   ├── service.go      # Business logic
│   │   └── server.go       # gRPC server
│   ├── models/             # Domain models
│   ├── proto/              # Protocol buffer definitions
│   └── Dockerfile          # Docker image definition
├── product/                 # Product microservice (in development)
│   ├── client/             # gRPC client for product service
│   ├── cmd/product/        # Service entry point
│   ├── config/             # Configuration management
│   ├── internal/           # Service implementation
│   ├── models/             # Domain models
│   ├── proto/              # Protocol buffer definitions
│   └── Dockerfile          # Docker image definition
├── pkg/                     # Shared packages
│   ├── auth/               # JWT authentication utilities
│   ├── crypt/              # Password hashing
│   ├── contextkeys/        # Context key definitions
│   ├── kafka/              # Kafka producer and consumer
│   └── middleware/         # HTTP/gRPC middleware
├── docker-compose.yaml     # Docker Compose configuration
├── go.mod
├── go.sum
└── Makefile
```

## Configuration

Services use environment variables for configuration:

**Account Service:**
```bash
export DATABASE_URL="postgres://user:password@localhost:5432/ecommerce?sslmode=disable"
export SECRET_KEY="your-secret-key-for-jwt"
export ISSUER="your-service-name"
```

**Product Service:**
```bash
export DATABASE_URL="postgres://user:password@localhost:5432/ecommerce?sslmode=disable"
# Additional product service configs...
```

## Setup

1. Clone the repository:
```bash
git clone git@github.com:meharifitih/e-commerce-microservices.git
cd e-commerce-microservices
```

2. Install dependencies:
```bash
go mod download
```

3. Generate gRPC code:
```bash
make generate-account-proto
```

4. Set up PostgreSQL database (if running locally):
```sql
CREATE DATABASE ecommerce;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
```

5. Set environment variables (see Configuration section)

## Running the Services

### Using Docker Compose (Recommended)

Start all services with Docker Compose:
```bash
docker-compose up -d
```

This will start:
- PostgreSQL database (port 5433, database: `mehari`)
- Account service (port 8080)

**Note:** The docker-compose file sets `DATABASE_URL` automatically. You may need to add `SECRET_KEY` and `ISSUER` environment variables to the account service in docker-compose.yaml for JWT functionality.

To view logs:
```bash
docker-compose logs -f account
```

To stop services:
```bash
docker-compose down
```

### Running Locally

**Account Service:**
```bash
cd account/cmd/account
go run main.go
```

The service will listen on port `8080` by default and automatically retry database connections.

**Product Service:**
```bash
cd product/cmd/product
go run main.go
```

## Service APIs

### Account Service

#### Register
Creates a new user account and returns a JWT token.

**Request:**
```protobuf
message RegisterRequest {
    string name = 1;
    string email = 2;
    string password = 3;
}
```

**Response:** JWT token (string)

#### Login
Authenticates a user and returns a JWT token.

**Request:**
```protobuf
message LoginRequest {
    string email = 1;
    string password = 2;
}
```

**Response:** JWT token (string)

#### GetAccount
Retrieves account information by ID.

**Request:** Account ID (string)

**Response:**
```protobuf
message AccountResponse {
    Account account = 1;
}
```

#### GetAccounts
Retrieves a paginated list of accounts.

**Request:**
```protobuf
message GetAccountsRequest {
    uint64 skip = 1;
    uint64 take = 2;
}
```

**Response:**
```protobuf
message GetAccountsResponse {
    repeated Account accounts = 1;
}
```

### Product Service (In Development)

The Product Service provides CRUD operations for products:

- `PostProduct` - Create a new product
- `GetProduct` - Get product by ID
- `GetProducts` - List products with filtering and pagination
- `UpdateProduct` - Update product details
- `DeleteProduct` - Delete a product

### Using the Client

```go
import "e-commerce-microservices/account/client"

// Create client
client, err := client.NewClient("localhost:8080")
if err != nil {
    log.Fatal(err)
}
defer client.Close()

// Register a new user
token, err := client.Register(ctx, "John Doe", "john@example.com", "password123")

// Login
token, err := client.Login(ctx, "john@example.com", "password123")

// Get account
account, err := client.GetAccount(ctx, accountID)

// Get accounts (paginated)
accounts, err := client.GetAccounts(ctx, 0, 10)
```

## Development

### Generating Protocol Buffers

```bash
make generate-account-proto
```

### Database Migrations

Services use GORM's auto-migration. Tables are created automatically on startup.

### Building Docker Images

Build the account service image:
```bash
docker build -f account/Dockerfile -t account-service .
```

### Kafka Integration

The project includes Kafka utilities for event-driven communication:
- **Producer**: Send events to Kafka topics
- **Consumer**: Consume events from Kafka topics

Example usage:
```go
import "e-commerce-microservices/pkg/kafka"

// Send message
kafka.SendMessageToRecommender(producerService, event, "topic-name")

// Start consumer
kafka.StartEventConsumer(ctx, consumerService, "topic-name", onEvent)
```

### Testing

```bash
go test ./...
```

## License

MIT

