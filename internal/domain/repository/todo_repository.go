package repository

import (
	"context"

	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/entity"
)

// TodoRepository defines the interface for TodoItem persistence
type TodoRepository interface {
	Create(ctx context.Context, todo *entity.TodoItem) error
	GetByID(ctx context.Context, id string) (*entity.TodoItem, error)
	GetAllTodos(ctx context.Context) ([]*entity.TodoItem, error)
}
