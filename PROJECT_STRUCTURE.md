# Project Structure

```
TodoProject/
├── cmd/
│   └── main.go                                    # Application entry point
│
├── internal/
│   ├── domain/                                    # Domain layer (business entities & interfaces)
│   │   ├── entity/
│   │   │   └── todo_item.go                      # TodoItem entity
│   │   ├── repository/
│   │   │   └── todo_repository.go                # TodoRepository interface
│   │   └── service/
│   │       ├── event_publisher.go                # EventPublisher interface
│   │       └── file_storage.go                   # FileStorage interface
│   │
│   ├── usecase/                                   # Use case layer (business logic)
│   │   ├── create_todo.go                        # CreateTodo use case
│   │   ├── create_todo_test.go                   # CreateTodo unit tests
│   │   ├── create_todo_bench_test.go             # CreateTodo benchmarks
│   │   ├── file_upload.go                        # FileUpload use case
│   │   ├── file_upload_test.go                   # FileUpload unit tests
│   │   └── file_upload_bench_test.go             # FileUpload benchmarks
│   │
│   ├── infrastructure/                            # Infrastructure layer (implementations)
│   │   ├── persistence/
│   │   │   ├── mysql_todo_repository.go          # MySQL TodoRepository implementation
│   │   │   ├── mysql_todo_repository_test.go     # Repository unit tests
│   │   │   └── mysql_todo_repository_bench_test.go # Repository benchmarks
│   │   ├── storage/
│   │   │   └── s3_file_storage.go                # S3 FileStorage implementation
│   │   └── stream/
│   │       ├── redis_event_publisher.go          # Redis EventPublisher implementation
│   │       ├── redis_event_publisher_test.go     # Publisher unit tests
│   │       └── redis_event_publisher_bench_test.go # Publisher benchmarks
│   │
│   ├── interface/                                 # Interface layer (HTTP handlers)
│   │   └── http/
│   │       └── handler/
│   │           ├── upload_handler.go             # File upload HTTP handler
│   │           └── todo_handler.go               # Todo creation HTTP handler
│   │
│   └── mocks/                                     # Mock implementations for testing
│       ├── mock_file_storage.go                  # Mock FileStorage
│       ├── mock_event_publisher.go               # Mock EventPublisher
│       └── mock_todo_repository.go               # Mock TodoRepository
│
├── migrations/                                    # Database migrations
│   ├── 001_create_todo_items_table.sql          # Initial table creation
│   └── init.sh                                   # Migration runner script
│
├── examples/                                      # Example usage and testing
│   ├── test_api.sh                               # API testing script
│   └── sample_requests.md                        # Sample API requests
│
├── docker-compose.yml                            # Docker Compose configuration
├── Dockerfile                                     # Application Docker image
├── Makefile                                       # Build and run commands
│
├── go.mod                                         # Go module definition
├── go.sum                                         # Go module checksums
│
├── README.md                                      # Project documentation
├── ARCHITECTURE.md                                # Architecture documentation
├── PROJECT_STRUCTURE.md                           # This file
│
└── .gitignore                                     # Git ignore rules
```

## File Counts

- **Go Source Files**: 14
- **Go Test Files**: 6  
- **Go Benchmark Files**: 4
- **Total Lines of Code**: ~2,000+

## Layer Breakdown

### Domain Layer (5 files)
- 1 entity
- 1 repository interface
- 2 service interfaces

### Use Case Layer (6 files)
- 2 use cases
- 2 test files
- 2 benchmark files

### Infrastructure Layer (6 files)
- 1 MySQL repository
- 1 S3 storage
- 1 Redis publisher
- 3 test/benchmark files

### Interface Layer (2 files)
- 2 HTTP handlers

### Mocks (3 files)
- 3 mock implementations

### Supporting Files
- 1 main entry point
- 2 migration files
- 2 example files
- 5 documentation files
- 3 configuration files (Docker, Makefile, go.mod)

## Dependencies

### Direct Dependencies
- `github.com/aws/aws-sdk-go` - AWS SDK for S3
- `github.com/go-sql-driver/mysql` - MySQL driver
- `github.com/google/uuid` - UUID generation
- `github.com/gorilla/mux` - HTTP router
- `github.com/redis/go-redis/v9` - Redis client
- `github.com/stretchr/testify` - Testing assertions
- `github.com/DATA-DOG/go-sqlmock` - SQL mocking for tests
- `go.uber.org/mock` - Mock generation

### External Services
- **MySQL 8.0** - Database
- **Redis 7** - Stream/Events
- **LocalStack** - S3 mock
- **Docker & Docker Compose** - Containerization

## Key Features

### Clean Architecture
✓ Clear separation of concerns
✓ Dependency inversion
✓ Framework independence
✓ Testable design

### Testing
✓ Unit tests for all use cases
✓ Mock implementations
✓ Repository tests with sqlmock
✓ Benchmark tests

### Infrastructure
✓ Docker Compose setup
✓ Automatic migrations
✓ Health checks
✓ Service dependencies

### Documentation
✓ Comprehensive README
✓ Architecture documentation
✓ API examples
✓ Testing scripts

## Build & Run

```bash
# Start all services
make run

# Run tests
make test

# Run benchmarks
make benchmark

# Stop services
make stop

# Clean up
make clean
```

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/usecase/...

# Run benchmarks
go test -bench=. ./...
```

## API Endpoints

- `GET /health` - Health check
- `POST /upload` - Upload file
- `POST /todo` - Create todo

## Ports

- **8080** - Application API
- **3306** - MySQL
- **6379** - Redis
- **4566** - LocalStack (S3)

## Environment Variables

All configuration via environment variables:
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`
- `REDIS_HOST`, `REDIS_PORT`
- `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`
- `PORT`

