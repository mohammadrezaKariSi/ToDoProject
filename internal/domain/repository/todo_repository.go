package repository

import (
	"context"

	"github.com/mohammadreza/todoproject/internal/domain/entity"
)

// TodoRepository defines the interface for TodoItem persistence
type TodoRepository interface {
	Create(ctx context.Context, todo *entity.TodoItem) error
	GetByID(ctx context.Context, id string) (*entity.TodoItem, error)
}

