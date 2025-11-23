package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/entity"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/repository"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/service"
)

// CreateTodoUseCase handles todo item creation
type CreateTodoUseCase struct {
	todoRepo       repository.TodoRepository
	eventPublisher service.EventPublisher
}

// NewCreateTodoUseCase creates a new CreateTodoUseCase
func NewCreateTodoUseCase(todoRepo repository.TodoRepository, eventPublisher service.EventPublisher) *CreateTodoUseCase {
	return &CreateTodoUseCase{
		todoRepo:       todoRepo,
		eventPublisher: eventPublisher,
	}
}

// CreateTodoInput represents the input for creating a todo item
type CreateTodoInput struct {
	Description string
	DueDate     time.Time
	FileID      string
}

// Execute creates a new todo item
func (uc *CreateTodoUseCase) Execute(ctx context.Context, input CreateTodoInput) (*entity.TodoItem, error) {
	// Validate input
	if input.Description == "" {
		return nil, fmt.Errorf("description cannot be empty")
	}

	if input.DueDate.IsZero() {
		return nil, fmt.Errorf("due date cannot be zero")
	}

	// Create todo entity
	todo := entity.NewTodoItem(input.Description, input.DueDate, input.FileID)

	// Save to repository
	if err := uc.todoRepo.Create(ctx, todo); err != nil {
		return nil, fmt.Errorf("failed to create todo: %w", err)
	}

	// Publish event to stream
	if err := uc.eventPublisher.PublishTodoCreated(ctx, todo); err != nil {
		// Log error but don't fail the operation
		// In a production system, you might want to implement a retry mechanism
		fmt.Printf("Warning: failed to publish todo created event: %v\n", err)
	}

	return todo, nil
}

