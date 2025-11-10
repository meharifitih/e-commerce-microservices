# E-Commerce Microservices

A microservices-based e-commerce platform built with Go, gRPC, and PostgreSQL.

## Overview

This project implements a distributed e-commerce system using microservices architecture. Currently includes an Account microservice that handles user authentication and account management.

## Architecture

- **Account Service**: gRPC-based microservice for user registration, authentication, and account management
- **Shared Packages**: Common utilities for authentication, cryptography, and middleware
- **gRPC Communication**: Inter-service communication via gRPC

## Tech Stack

- **Go 1.24+**
- **gRPC** - Service communication
- **GORM** - ORM for database operations
- **PostgreSQL** - Primary database
- **JWT** - Authentication tokens
- **Gin** - HTTP framework (for middleware)

## Prerequisites

- Go 1.24 or higher
- PostgreSQL database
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
│   └── proto/              # Protocol buffer definitions
├── pkg/                     # Shared packages
│   ├── auth/               # JWT authentication utilities
│   ├── crypt/              # Password hashing
│   ├── contextkeys/        # Context key definitions
│   └── middleware/         # HTTP/gRPC middleware
├── go.mod
├── go.sum
└── Makefile
```

## Configuration

The service uses environment variables for configuration:

```bash
export DATABASE_URL="postgres://user:password@localhost:5432/ecommerce?sslmode=disable"
export SECRET_KEY="your-secret-key-for-jwt"
export ISSUER="your-service-name"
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

4. Set up PostgreSQL database:
```sql
CREATE DATABASE ecommerce;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
```

5. Set environment variables (see Configuration section)

## Running the Service

Start the Account service:
```bash
cd account/cmd/account
go run main.go
```

The service will listen on port `8080` by default.

## Account Service API

### gRPC Methods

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

The service uses GORM's auto-migration. Tables are created automatically on startup.

### Testing

```bash
go test ./...
```

## License

MIT

