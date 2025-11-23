# Testing Guide

This document provides comprehensive information about testing the Todo Project.

## Table of Contents

1. [Running Tests](#running-tests)
2. [Test Structure](#test-structure)
3. [Unit Tests](#unit-tests)
4. [Benchmarks](#benchmarks)
5. [Mock Implementations](#mock-implementations)
6. [Integration Testing](#integration-testing)
7. [Test Coverage](#test-coverage)

## Running Tests

### Run All Tests

```bash
make test
```

This will:
- Run all unit tests
- Show test coverage
- Generate coverage report

### Run Tests for Specific Package

```bash
# Use case tests
go test ./internal/usecase/...

# Infrastructure tests
go test ./internal/infrastructure/...

# All tests with verbose output
go test -v ./...
```

### Run with Race Detection

```bash
go test -race ./...
```

### Run Specific Test

```bash
go test -v -run TestCreateTodoUseCase_Execute_Success ./internal/usecase/
```

## Test Structure

Tests are organized alongside the code they test:

```
internal/
├── usecase/
│   ├── create_todo.go              # Implementation
│   ├── create_todo_test.go         # Unit tests
│   └── create_todo_bench_test.go   # Benchmarks
```

### Naming Conventions

- Test files: `*_test.go`
- Benchmark files: `*_bench_test.go`
- Test functions: `TestFunctionName_Scenario`
- Benchmark functions: `BenchmarkFunctionName`

## Unit Tests

### Use Case Tests

#### FileUploadUseCase Tests

Location: `internal/usecase/file_upload_test.go`

**Test Cases:**
- ✓ Upload with valid file
- ✓ Invalid content type rejection
- ✓ File size validation
- ✓ Storage error handling
- ✓ All allowed content types

**Example:**
```bash
go test -v -run TestFileUploadUseCase ./internal/usecase/
```

#### CreateTodoUseCase Tests

Location: `internal/usecase/create_todo_test.go`

**Test Cases:**
- ✓ Create todo with file
- ✓ Create todo without file
- ✓ Empty description validation
- ✓ Zero due date validation
- ✓ Repository error handling
- ✓ Publisher error handling (non-blocking)

**Example:**
```bash
go test -v -run TestCreateTodoUseCase ./internal/usecase/
```

### Infrastructure Tests

#### MySQLTodoRepository Tests

Location: `internal/infrastructure/persistence/mysql_todo_repository_test.go`

Uses `sqlmock` to test database operations without actual database.

**Test Cases:**
- ✓ Create todo successfully
- ✓ Create with database error
- ✓ Get todo by ID
- ✓ Get with not found error

**Example:**
```bash
go test -v ./internal/infrastructure/persistence/
```

#### RedisEventPublisher Tests

Location: `internal/infrastructure/stream/redis_event_publisher_test.go`

**Test Cases:**
- ✓ Event serialization
- ✓ Event structure validation

**Example:**
```bash
go test -v ./internal/infrastructure/stream/
```

## Benchmarks

### Running Benchmarks

```bash
# Run all benchmarks
make benchmark

# Run specific benchmark
go test -bench=BenchmarkCreateTodo ./internal/usecase/

# Run with memory allocation statistics
go test -bench=. -benchmem ./...

# Run for specific duration
go test -bench=. -benchtime=10s ./...
```

### Available Benchmarks

#### FileUpload Benchmarks

```bash
go test -bench=BenchmarkFileUpload ./internal/usecase/
```

**Benchmarks:**
- `BenchmarkFileUploadUseCase_Upload` - Standard file upload
- `BenchmarkFileUploadUseCase_Upload_LargeFile` - 1MB file upload
- `BenchmarkFileUploadUseCase_Upload_Validation` - Validation performance

#### CreateTodo Benchmarks

```bash
go test -bench=BenchmarkCreateTodo ./internal/usecase/
```

**Benchmarks:**
- `BenchmarkCreateTodoUseCase_Execute` - Todo creation with file
- `BenchmarkCreateTodoUseCase_Execute_WithoutFileID` - Todo creation without file
- `BenchmarkCreateTodoUseCase_Execute_Validation` - Validation performance

#### Repository Benchmarks

```bash
go test -bench=BenchmarkMySQLTodoRepository ./internal/infrastructure/persistence/
```

**Benchmarks:**
- `BenchmarkMySQLTodoRepository_Create` - Insert performance
- `BenchmarkMySQLTodoRepository_GetByID` - Query performance

#### Publisher Benchmarks

```bash
go test -bench=BenchmarkRedisEventPublisher ./internal/infrastructure/stream/
```

**Benchmarks:**
- `BenchmarkRedisEventPublisher_PublishTodoCreated` - Standard publish
- `BenchmarkRedisEventPublisher_PublishTodoCreated_LargeDescription` - Large payload

### Interpreting Benchmark Results

```
BenchmarkCreateTodo-8    50000    35642 ns/op    2048 B/op    24 allocs/op
```

- `BenchmarkCreateTodo-8`: Benchmark name with GOMAXPROCS=8
- `50000`: Number of iterations
- `35642 ns/op`: Nanoseconds per operation
- `2048 B/op`: Bytes allocated per operation
- `24 allocs/op`: Number of allocations per operation

## Mock Implementations

### MockFileStorage

Location: `internal/mocks/mock_file_storage.go`

**Usage:**
```go
mockStorage := mocks.NewMockFileStorage()

// Set custom behavior
mockStorage.UploadFunc = func(ctx context.Context, fileID string, reader io.Reader, contentType string, size int64) error {
    return errors.New("upload failed")
}

// Use in tests
useCase := usecase.NewFileUploadUseCase(mockStorage)

// Check call count
assert.Equal(t, 1, mockStorage.UploadCallCount())
```

### MockEventPublisher

Location: `internal/mocks/mock_event_publisher.go`

**Usage:**
```go
mockPublisher := mocks.NewMockEventPublisher()

// Set custom behavior
mockPublisher.PublishTodoCreatedFunc = func(ctx context.Context, todo *entity.TodoItem) error {
    return nil
}

// Check published events
assert.Equal(t, 1, mockPublisher.PublishCallCount())
publishedTodos := mockPublisher.GetPublishedTodos()
```

### MockTodoRepository

Location: `internal/mocks/mock_todo_repository.go`

**Usage:**
```go
mockRepo := mocks.NewMockTodoRepository()

// Set custom behavior
mockRepo.CreateFunc = func(ctx context.Context, todo *entity.TodoItem) error {
    return nil
}

// Check stored data
todos := mockRepo.GetAllTodos()
assert.Equal(t, 1, len(todos))
```

## Integration Testing

Integration tests can be run against real services using Docker Compose.

### Setup Test Environment

```bash
# Start services
make run

# Wait for services to be ready
sleep 10
```

### Run Integration Tests

```bash
# Using the test script
./examples/test_api.sh

# Manual testing
curl http://localhost:8080/health
```

### Sample Integration Test

```go
func TestIntegration_CreateTodo(t *testing.T) {
    // Skip if not in integration test mode
    if testing.Short() {
        t.Skip("Skipping integration test")
    }

    // Connect to real database
    db, err := sql.Open("mysql", "root:password@tcp(localhost:3306)/tododb")
    require.NoError(t, err)
    defer db.Close()

    // Create repository with real database
    repo := persistence.NewMySQLTodoRepository(db)

    // Create todo
    todo := entity.NewTodoItem("Integration test", time.Now().Add(24*time.Hour), "")
    err = repo.Create(context.Background(), todo)
    require.NoError(t, err)

    // Verify
    retrieved, err := repo.GetByID(context.Background(), todo.ID.String())
    require.NoError(t, err)
    assert.Equal(t, todo.Description, retrieved.Description)
}
```

### Run Integration Tests Only

```bash
# Run all tests (including integration)
go test ./... -v

# Skip integration tests (run only fast unit tests)
go test ./... -short
```

## Test Coverage

### Generate Coverage Report

```bash
# Run tests with coverage
go test -coverprofile=coverage.out ./...

# View coverage in terminal
go tool cover -func=coverage.out

# Generate HTML coverage report
go tool cover -html=coverage.out -o coverage.html

# Open in browser
xdg-open coverage.html  # Linux
open coverage.html      # macOS
```

### Coverage by Package

```bash
# Use case coverage
go test -cover ./internal/usecase/

# Infrastructure coverage
go test -cover ./internal/infrastructure/...

# All packages
go test -cover ./...
```

### Coverage Goals

- **Domain Layer**: N/A (interfaces only)
- **Use Case Layer**: > 90%
- **Infrastructure Layer**: > 80%
- **Interface Layer**: > 80%
- **Overall**: > 85%

## Writing New Tests

### Test Template

```go
package usecase

import (
    "context"
    "testing"
    
    "github.com/mohammadrezaKariSi/ToDoProject/internal/mocks"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestNewFeature_Success(t *testing.T) {
    // Arrange
    mockDep := mocks.NewMockDependency()
    useCase := NewFeatureUseCase(mockDep)
    
    ctx := context.Background()
    input := FeatureInput{
        Field: "value",
    }
    
    // Act
    result, err := useCase.Execute(ctx, input)
    
    // Assert
    require.NoError(t, err)
    assert.NotNil(t, result)
    assert.Equal(t, "expected", result.Field)
    assert.Equal(t, 1, mockDep.CallCount())
}

func TestNewFeature_Error(t *testing.T) {
    // Arrange
    mockDep := mocks.NewMockDependency()
    mockDep.MethodFunc = func(ctx context.Context) error {
        return errors.New("dependency error")
    }
    useCase := NewFeatureUseCase(mockDep)
    
    // Act
    result, err := useCase.Execute(context.Background(), input)
    
    // Assert
    require.Error(t, err)
    assert.Nil(t, result)
    assert.Contains(t, err.Error(), "dependency error")
}
```

### Benchmark Template

```go
func BenchmarkNewFeature(b *testing.B) {
    // Setup
    mockDep := mocks.NewMockDependency()
    useCase := NewFeatureUseCase(mockDep)
    ctx := context.Background()
    input := FeatureInput{Field: "value"}
    
    // Reset timer before loop
    b.ResetTimer()
    
    // Run benchmark
    for i := 0; i < b.N; i++ {
        _, _ = useCase.Execute(ctx, input)
    }
}
```

## Continuous Integration

### GitHub Actions Example

```yaml
name: Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.23'
      
      - name: Run tests
        run: make test
      
      - name: Run benchmarks
        run: make benchmark
      
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          file: ./coverage.out
```

## Test Database

For integration tests with real MySQL:

```bash
# Create test database
docker exec -it todo_mysql mysql -uroot -ppassword -e "CREATE DATABASE IF NOT EXISTS tododb_test;"

# Run migrations on test database
DB_NAME=tododb_test make migrate

# Run tests with test database
DB_NAME=tododb_test go test ./internal/infrastructure/persistence/
```

## Troubleshooting Tests

### Tests Hanging

```bash
# Run with timeout
go test -timeout 30s ./...
```

### Race Conditions

```bash
# Run with race detector
go test -race ./...
```

### Verbose Output

```bash
# Show all test output
go test -v ./...

# Show only failed tests
go test ./...
```

### Clean Test Cache

```bash
# Clean test cache
go clean -testcache

# Run tests without cache
go test -count=1 ./...
```

## Best Practices

1. **Test Independence**: Each test should be independent
2. **Use Mocks**: Mock external dependencies
3. **Clear Names**: Test names should describe what they test
4. **AAA Pattern**: Arrange, Act, Assert
5. **Table-Driven Tests**: Use for testing multiple scenarios
6. **Context Usage**: Always pass context to functions
7. **Cleanup**: Use `defer` for cleanup
8. **Error Checking**: Use `require` for setup, `assert` for checks

## Resources

- [Go Testing Package](https://pkg.go.dev/testing)
- [Testify Documentation](https://github.com/stretchr/testify)
- [sqlmock Documentation](https://github.com/DATA-DOG/go-sqlmock)
- [Table-Driven Tests](https://dave.cheney.net/2019/05/07/prefer-table-driven-tests)

