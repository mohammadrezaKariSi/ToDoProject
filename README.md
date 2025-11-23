# Todo Project

A production-ready Todo Service built with Go, following Clean Architecture principles. This service manages TodoItem entities with file upload capabilities, MySQL persistence, Redis Stream event publishing, and S3 storage integration.

## Features

- **RESTful API** for managing todo items
- **File Upload** with validation (type, size limits)
- **MySQL** for persistent storage
- **Redis Stream** for event publishing
- **S3 (LocalStack)** for file storage
- **Clean Architecture** with clear separation of concerns
- **Comprehensive Unit Tests** with mocks
- **Benchmarking** for performance testing
- **Docker Compose** for easy deployment
- **Automatic Database Migrations**

## Architecture

The project follows Clean Architecture principles with the following layers:

```
├── cmd/                    # Application entry point
├── internal/
│   ├── domain/            # Domain layer (entities, interfaces)
│   │   ├── entity/        # Business entities
│   │   ├── repository/    # Repository interfaces
│   │   └── service/       # Service interfaces
│   ├── usecase/           # Use case layer (business logic)
│   ├── interface/         # Interface layer (HTTP handlers)
│   │   └── http/handler/
│   ├── infrastructure/    # Infrastructure layer (implementations)
│   │   ├── persistence/   # Database implementations
│   │   ├── storage/       # S3 storage implementation
│   │   └── stream/        # Redis stream implementation
│   └── mocks/             # Mock implementations for testing
└── migrations/            # Database migration scripts
```

## Prerequisites

Ensure you have the following tools installed:

- **Docker** (version 20.10+)
- **Docker Compose** (version 2.0+)
- **Make**
- **Go** (version 1.23 or newer) - for local development

## Quick Start

### 1. Clone the repository

```bash
git clone <repository-url>
cd TodoProject
```

### 2. Start the project

```bash
make run
```

This command will:
- Start MySQL database
- Start Redis server
- Start LocalStack (S3 mock)
- Run database migrations automatically
- Start the Todo API service

The API will be available at `http://localhost:8080`

### 3. Verify the service is running

```bash
curl http://localhost:8080/health
```

Expected response: `OK`

## API Endpoints

### 1. Upload File

Upload a file and receive a `fileId` to associate with todo items.

**Endpoint:** `POST /upload`

**Content-Type:** `multipart/form-data`

**Allowed File Types:**
- `image/jpeg`
- `image/png`
- `image/gif`
- `text/plain`
- `application/pdf`

**Max File Size:** 10 MB

**Example:**

```bash
curl -X POST http://localhost:8080/upload \
  -F "file=@/path/to/your/file.jpg"
```

**Response:**

```json
{
  "file_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

### 2. Create Todo Item

Create a new todo item with optional file attachment.

**Endpoint:** `POST /todo`

**Content-Type:** `application/json`

**Request Body:**

```json
{
  "description": "Complete the project documentation",
  "due_date": "2024-12-31T23:59:59Z",
  "file_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Example:**

```bash
curl -X POST http://localhost:8080/todo \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Complete the project documentation",
    "due_date": "2024-12-31T23:59:59Z",
    "file_id": "550e8400-e29b-41d4-a716-446655440000"
  }'
```

**Response:**

```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "description": "Complete the project documentation",
  "due_date": "2024-12-31T23:59:59Z",
  "file_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

## Complete Workflow Example

```bash
# 1. Upload a file
FILE_ID=$(curl -s -X POST http://localhost:8080/upload \
  -F "file=@document.pdf" | jq -r '.file_id')

# 2. Create a todo item with the file
curl -X POST http://localhost:8080/todo \
  -H "Content-Type: application/json" \
  -d "{
    \"description\": \"Review project documentation\",
    \"due_date\": \"2024-12-31T23:59:59Z\",
    \"file_id\": \"$FILE_ID\"
  }"
```

## Development

### Running Tests

Run all unit tests with coverage:

```bash
make test
```

This will:
- Run all unit tests
- Generate a coverage report
- Display coverage statistics

### Running Benchmarks

Run performance benchmarks:

```bash
make benchmark
```

This will benchmark:
- TodoItem insertion into MySQL
- File upload to S3
- Message publishing to Redis Stream

### Building Locally

Build the application binary:

```bash
make build
```

The binary will be created at `bin/todoapp`

### Viewing Logs

View application logs in real-time:

```bash
make logs
```

### Stopping the Project

Stop all containers:

```bash
make stop
```

### Cleaning Up

Remove all containers, volumes, and generated files:

```bash
make clean
```

## Database Migrations

Database migrations run automatically when you start the project with `make run`.

To run migrations manually:

```bash
make migrate
```

### Migration Files

Migrations are located in the `migrations/` directory:

- `001_create_todo_items_table.sql` - Creates the todo_items table

## Testing

The project includes comprehensive unit tests with mock implementations:

### Test Coverage

- **Use Cases:** File upload, todo creation
- **Infrastructure:** MySQL repository, Redis publisher
- **Validation:** File type, size, input validation
- **Error Handling:** Database errors, storage errors, publisher errors

### Mock Implementations

Mocks are located in `internal/mocks/`:

- `MockFileStorage` - Mocks S3 file storage
- `MockEventPublisher` - Mocks Redis stream publisher
- `MockTodoRepository` - Mocks MySQL repository

### Running Specific Tests

```bash
# Run tests for a specific package
go test -v ./internal/usecase/...

# Run a specific test
go test -v -run TestCreateTodoUseCase_Execute_Success ./internal/usecase/

# Run tests with race detection
go test -race ./...
```

## Environment Variables

The following environment variables can be configured:

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | `localhost` | MySQL host |
| `DB_PORT` | `3306` | MySQL port |
| `DB_USER` | `root` | MySQL user |
| `DB_PASSWORD` | `password` | MySQL password |
| `DB_NAME` | `tododb` | MySQL database name |
| `REDIS_HOST` | `localhost` | Redis host |
| `REDIS_PORT` | `6379` | Redis port |
| `S3_ENDPOINT` | `http://localhost:4566` | S3 endpoint (LocalStack) |
| `S3_REGION` | `us-east-1` | S3 region |
| `S3_BUCKET` | `todo-files` | S3 bucket name |
| `PORT` | `8080` | Application port |

## Project Structure Details

### Domain Layer (`internal/domain/`)

Contains the core business entities and interfaces:

- **Entities:** Pure business objects (TodoItem)
- **Repository Interfaces:** Define data access contracts
- **Service Interfaces:** Define external service contracts

### Use Case Layer (`internal/usecase/`)

Contains business logic:

- `FileUploadUseCase` - Handles file upload with validation
- `CreateTodoUseCase` - Handles todo item creation

### Infrastructure Layer (`internal/infrastructure/`)

Implements the interfaces defined in the domain layer:

- **Persistence:** MySQL implementation of TodoRepository
- **Storage:** S3 implementation of FileStorage
- **Stream:** Redis Stream implementation of EventPublisher

### Interface Layer (`internal/interface/`)

HTTP handlers that expose the API:

- `UploadHandler` - Handles file upload requests
- `TodoHandler` - Handles todo creation requests

## Troubleshooting

### Port Already in Use

If you see port conflict errors:

```bash
# Check what's using the port
sudo lsof -i :8080
sudo lsof -i :3306
sudo lsof -i :6379

# Stop the project and try again
make clean
make run
```

### Database Connection Issues

If you see database connection errors:

```bash
# Check MySQL logs
docker-compose logs mysql

# Restart the containers
make clean
make run
```

### LocalStack Issues

If S3 operations fail:

```bash
# Check LocalStack logs
docker-compose logs localstack

# Verify LocalStack is healthy
curl http://localhost:4566/_localstack/health
```

## Additional Makefile Commands

```bash
make help       # Show all available commands
make deps       # Install Go dependencies
make fmt        # Format Go code
make lint       # Run linter (requires golangci-lint)
```

## Design Decisions

### Clean Architecture

The project strictly follows Clean Architecture principles:

1. **Dependency Rule:** Dependencies point inward (infrastructure → use case → domain)
2. **Interface Abstraction:** External services are accessed via interfaces
3. **Testability:** All layers can be tested independently with mocks
4. **Framework Independence:** Domain logic is independent of frameworks

### Error Handling

- Input validation errors return 400 Bad Request
- Database errors are wrapped with context
- Event publishing errors are logged but don't fail the operation (at-least-once delivery)

### Testing Strategy

- Unit tests use mocks to isolate components
- Integration tests can be added by connecting to real services
- Benchmarks measure performance of key operations

## Performance Considerations

- Connection pooling for MySQL
- Redis pipelining for bulk operations
- Context-aware operations with timeout support
- Proper resource cleanup (defer statements)

## Security Considerations

- File type validation prevents malicious uploads
- File size limits prevent DoS attacks
- SQL injection prevention via parameterized queries
- UUID for unpredictable identifiers

## License

This project is created for technical assessment purposes.

## Contact

For questions or issues, please open an issue in the repository.

