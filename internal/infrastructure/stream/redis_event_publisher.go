package stream

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/entity"
	"github.com/redis/go-redis/v9"
)

// RedisEventPublisher implements EventPublisher using Redis Streams
type RedisEventPublisher struct {
	client     *redis.Client
	streamName string
}

// NewRedisEventPublisher creates a new RedisEventPublisher
func NewRedisEventPublisher(client *redis.Client, streamName string) *RedisEventPublisher {
	return &RedisEventPublisher{
		client:     client,
		streamName: streamName,
	}
}

// TodoCreatedEvent represents a todo created event
type TodoCreatedEvent struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	DueDate     string `json:"due_date"`
	FileID      string `json:"file_id"`
}

// PublishTodoCreated publishes a todo created event to Redis Stream
func (p *RedisEventPublisher) PublishTodoCreated(ctx context.Context, todo *entity.TodoItem) error {
	event := TodoCreatedEvent{
		ID:          todo.ID.String(),
		Description: todo.Description,
		DueDate:     todo.DueDate.Format("2006-01-02T15:04:05Z07:00"),
		FileID:      todo.FileID,
	}

	eventJSON, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	err = p.client.XAdd(ctx, &redis.XAddArgs{
		Stream: p.streamName,
		Values: map[string]interface{}{
			"event_type": "todo_created",
			"payload":    string(eventJSON),
		},
	}).Err()

	if err != nil {
		return fmt.Errorf("failed to publish to Redis stream: %w", err)
	}

	return nil
}

