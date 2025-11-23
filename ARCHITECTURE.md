# Architecture Documentation

## Overview

This document describes the architecture of the Todo Project, which follows Clean Architecture principles as defined by Robert C. Martin.

## Clean Architecture Principles

The project is organized into four main layers, with dependencies pointing inward:

```
┌─────────────────────────────────────────────────────┐
│              External Services                       │
│  (MySQL, Redis, S3/LocalStack, HTTP)               │
└─────────────────────────────────────────────────────┘
                      ▲
                      │
┌─────────────────────────────────────────────────────┐
│         Infrastructure Layer                         │
│  - Persistence (MySQL Repository)                    │
│  - Storage (S3 File Storage)                        │
│  - Stream (Redis Event Publisher)                   │
│  - HTTP Handlers                                     │
└─────────────────────────────────────────────────────┘
                      ▲
                      │
┌─────────────────────────────────────────────────────┐
│            Use Case Layer                            │
│  - FileUploadUseCase                                │
│  - CreateTodoUseCase                                │
└─────────────────────────────────────────────────────┘
                      ▲
                      │
┌─────────────────────────────────────────────────────┐
│            Domain Layer                              │
│  - Entities (TodoItem)                              │
│  - Repository Interfaces                            │
│  - Service Interfaces                               │
└─────────────────────────────────────────────────────┘
```

## Layer Descriptions

### 1. Domain Layer (`internal/domain/`)

The innermost layer containing enterprise business rules.

**Characteristics:**
- No dependencies on outer layers
- Pure Go code with no framework dependencies
- Contains the most stable code

**Components:**

#### Entities (`entity/`)
- `TodoItem`: Core business entity representing a todo item with:
  - ID (UUID)
  - Description
  - DueDate
  - FileID (reference to uploaded file)

#### Repository Interfaces (`repository/`)
- `TodoRepository`: Defines data access operations
  - `Create(ctx, todo) error`
  - `GetByID(ctx, id) (*TodoItem, error)`

#### Service Interfaces (`service/`)
- `FileStorage`: Defines file storage operations
  - `Upload(ctx, fileID, reader, contentType, size) error`
  - `Download(ctx, fileID) (ReadCloser, error)`
  - `Delete(ctx, fileID) error`

- `EventPublisher`: Defines event publishing operations
  - `PublishTodoCreated(ctx, todo) error`

### 2. Use Case Layer (`internal/usecase/`)

Contains application-specific business rules.

**Characteristics:**
- Depends only on domain layer
- Orchestrates the flow of data to and from entities
- Implements business logic

**Components:**

#### FileUploadUseCase
**Responsibility:** Handle file uploads with validation

**Business Rules:**
- Maximum file size: 10 MB
- Allowed content types: JPEG, PNG, GIF, PDF, Plain text
- Generate unique file IDs using UUID

**Dependencies:**
- FileStorage interface (from domain layer)

**Methods:**
- `Upload(ctx, reader, contentType, size) (fileID, error)`

#### CreateTodoUseCase
**Responsibility:** Create todo items and publish events

**Business Rules:**
- Description cannot be empty
- Due date must be valid (non-zero)
- File ID is optional

**Dependencies:**
- TodoRepository interface (from domain layer)
- EventPublisher interface (from domain layer)

**Methods:**
- `Execute(ctx, input) (*TodoItem, error)`

### 3. Infrastructure Layer (`internal/infrastructure/`)

Implements the interfaces defined in the domain layer.

**Characteristics:**
- Depends on domain layer (via interfaces)
- Contains framework and external service integrations
- Most volatile layer (changes when external services change)

**Components:**

#### Persistence (`persistence/`)
**MySQLTodoRepository**
- Implements `TodoRepository` interface
- Uses `database/sql` and MySQL driver
- Handles UUID serialization/deserialization
- Provides parameterized queries for SQL injection prevention

#### Storage (`storage/`)
**S3FileStorage**
- Implements `FileStorage` interface
- Uses AWS SDK for Go
- Supports both AWS S3 and LocalStack
- Handles multipart uploads

#### Stream (`stream/`)
**RedisEventPublisher**
- Implements `EventPublisher` interface
- Uses Redis Streams (XADD command)
- Serializes events to JSON
- Provides at-least-once delivery guarantee

### 4. Interface Layer (`internal/interface/`)

Adapters that convert data from external formats to internal formats.

**Components:**

#### HTTP Handlers (`http/handler/`)

**UploadHandler**
- Endpoint: `POST /upload`
- Accepts: multipart/form-data
- Returns: JSON with file_id
- Validates: file type and size
- Handles: multipart form parsing

**TodoHandler**
- Endpoint: `POST /todo`
- Accepts: JSON
- Returns: JSON with created todo
- Validates: description, due_date
- Converts: ISO 8601 dates to time.Time

## Dependency Inversion

All dependencies point inward, following the Dependency Inversion Principle:

```go
// Domain layer defines the interface
type FileStorage interface {
    Upload(ctx, fileID, reader, contentType, size) error
}

// Use case depends on the interface
type FileUploadUseCase struct {
    fileStorage service.FileStorage  // Interface, not concrete type
}

// Infrastructure implements the interface
type S3FileStorage struct {
    client *s3.S3
    bucket string
}
func (s *S3FileStorage) Upload(...) error { /* implementation */ }

// Main wires everything together
fileStorage := storage.NewS3FileStorage(s3Client, bucket)
useCase := usecase.NewFileUploadUseCase(fileStorage)
```

## Data Flow

### Example: Creating a Todo with File Upload

```
1. Client
   │
   ▼
2. HTTP Handler (Interface Layer)
   │ - Parse HTTP request
   │ - Validate request format
   ▼
3. Use Case (Use Case Layer)
   │ - Validate business rules
   │ - Create domain entity
   ▼
4. Repository (Infrastructure Layer)
   │ - Convert entity to DB format
   │ - Execute SQL query
   ▼
5. MySQL Database
   │
   ▼
6. Event Publisher (Infrastructure Layer)
   │ - Serialize event to JSON
   │ - Publish to Redis Stream
   ▼
7. Redis
   │
   ▼
8. Return response through layers
```

## Testing Strategy

### Unit Tests

Each layer is tested independently using mocks:

```go
// Test use case with mock repository
mockRepo := mocks.NewMockTodoRepository()
useCase := usecase.NewCreateTodoUseCase(mockRepo, mockPublisher)
todo, err := useCase.Execute(ctx, input)
```

**Benefits:**
- Fast execution
- No external dependencies
- Isolated failures
- Easy to write

### Integration Tests

Test interactions between layers with real services:

```go
// Test repository with real MySQL
db := connectToTestDatabase()
repo := persistence.NewMySQLTodoRepository(db)
err := repo.Create(ctx, todo)
```

**Benefits:**
- Verify actual behavior
- Catch integration issues
- Test database queries

### Benchmarks

Measure performance of critical operations:

```go
func BenchmarkCreateTodo(b *testing.B) {
    for i := 0; i < b.N; i++ {
        useCase.Execute(ctx, input)
    }
}
```

## Error Handling

### Layered Error Handling

Errors are wrapped at each layer to provide context:

```go
// Infrastructure layer
if err := db.Exec(...); err != nil {
    return fmt.Errorf("failed to insert todo: %w", err)
}

// Use case layer
if err := repo.Create(ctx, todo); err != nil {
    return nil, fmt.Errorf("failed to create todo: %w", err)
}
```

### Error Types

1. **Validation Errors** (400 Bad Request)
   - Invalid input format
   - Business rule violations
   - Missing required fields

2. **Not Found Errors** (404 Not Found)
   - Resource doesn't exist

3. **Internal Errors** (500 Internal Server Error)
   - Database failures
   - External service failures

## Configuration

### Environment-based Configuration

All configuration comes from environment variables:

```go
dbHost := getEnv("DB_HOST", "localhost")
```

**Benefits:**
- 12-factor app compliance
- Easy to change per environment
- No secrets in code

### Default Values

Sensible defaults for local development:
- MySQL: localhost:3306
- Redis: localhost:6379
- S3: http://localhost:4566 (LocalStack)

## Concurrency

### Thread Safety

- **HTTP Handlers**: Each request runs in its own goroutine
- **Database**: Connection pool managed by sql.DB
- **Redis**: Connection pool managed by redis client
- **S3**: Client is thread-safe

### Context Usage

All operations accept `context.Context`:
- Enables request cancellation
- Supports timeout propagation
- Allows trace ID propagation

```go
func (uc *CreateTodoUseCase) Execute(ctx context.Context, input CreateTodoInput) (*entity.TodoItem, error)
```

## Scalability Considerations

### Horizontal Scaling

The application is stateless and can be scaled horizontally:
- Multiple instances can run behind a load balancer
- No in-memory state
- All state in external services (MySQL, Redis, S3)

### Database Scaling

- **Read Replicas**: Can add read replicas for queries
- **Connection Pooling**: sql.DB manages connection pool
- **Indexes**: Proper indexes on commonly queried fields

### Redis Scaling

- **Redis Cluster**: Can use Redis Cluster for high availability
- **Consumer Groups**: Multiple consumers can read from streams
- **Partitioning**: Can partition streams by key

### S3 Scaling

- S3 automatically scales
- Can use CloudFront CDN for file downloads
- Can implement multipart uploads for large files

## Security Considerations

### Input Validation

- File type validation (whitelist)
- File size limits
- SQL injection prevention (parameterized queries)
- UUID for unpredictable IDs

### Authentication & Authorization

Current implementation doesn't include auth, but can be added:

```go
// Add middleware
router.Use(authMiddleware)

// Check permissions in handlers
if !canCreateTodo(user) {
    return http.StatusForbidden
}
```

### Data Protection

- TLS for API communication
- Encrypted connections to databases
- IAM roles for S3 access
- Secrets management (AWS Secrets Manager, Vault)

## Monitoring & Observability

### Logging

Structured logging can be added:

```go
logger.Info("todo created",
    "todo_id", todo.ID,
    "user_id", userID,
    "file_id", todo.FileID)
```

### Metrics

Key metrics to track:
- Request rate
- Error rate
- Response time (p50, p95, p99)
- Database query time
- S3 upload time
- Redis publish time

### Tracing

Distributed tracing with OpenTelemetry:
- Trace requests across layers
- Identify bottlenecks
- Debug production issues

## Future Enhancements

### Potential Improvements

1. **Authentication & Authorization**
   - JWT tokens
   - OAuth 2.0
   - Role-based access control

2. **Event Consumer**
   - Consume events from Redis Stream
   - Process asynchronously
   - Send notifications

3. **Caching**
   - Cache frequently accessed todos
   - Redis cache layer
   - Cache invalidation strategy

4. **Rate Limiting**
   - Prevent abuse
   - Per-user limits
   - Token bucket algorithm

5. **Pagination**
   - List todos with pagination
   - Cursor-based pagination
   - Filter and sort options

6. **File Download**
   - Endpoint to download files
   - Pre-signed URLs
   - Streaming support

7. **Search**
   - Full-text search on descriptions
   - Elasticsearch integration
   - Search by date range

8. **Audit Log**
   - Track all changes
   - Who did what when
   - Compliance requirements

## Conclusion

This architecture provides:

- **Maintainability**: Clear separation of concerns
- **Testability**: Easy to test with mocks
- **Flexibility**: Easy to swap implementations
- **Scalability**: Stateless and horizontally scalable
- **Reliability**: Error handling at each layer

The Clean Architecture approach ensures that the business logic remains independent of frameworks and external services, making the codebase easier to understand, test, and maintain over time.

