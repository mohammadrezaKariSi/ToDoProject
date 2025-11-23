package service

import (
	"context"

	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/entity"
)

// EventPublisher defines the interface for publishing events
type EventPublisher interface {
	PublishTodoCreated(ctx context.Context, todo *entity.TodoItem) error
}

