package stream

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/entity"
	"github.com/redis/go-redis/v9"
)

func BenchmarkRedisEventPublisher_PublishTodoCreated(b *testing.B) {
	// Create a mini-redis mock client
	// In real benchmarks, you would connect to an actual Redis instance
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	publisher := NewRedisEventPublisher(client, "test-stream")

	todo := &entity.TodoItem{
		ID:          uuid.New(),
		Description: "Test todo for benchmarking",
		DueDate:     time.Now(),
		FileID:      "test-file-id",
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = publisher.PublishTodoCreated(ctx, todo)
	}
}

func BenchmarkRedisEventPublisher_PublishTodoCreated_LargeDescription(b *testing.B) {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	publisher := NewRedisEventPublisher(client, "test-stream")

	// Create a todo with a large description
	description := ""
	for i := 0; i < 1000; i++ {
		description += "This is a test description for benchmarking purposes. "
	}

	todo := &entity.TodoItem{
		ID:          uuid.New(),
		Description: description,
		DueDate:     time.Now(),
		FileID:      "test-file-id",
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = publisher.PublishTodoCreated(ctx, todo)
	}
}

