package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/entity"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/mocks"
	"github.com/stretchr/testify/assert"
)

func TestCreateTodoUseCase_Execute_Success(t *testing.T) {
	mockRepo := mocks.NewMockTodoRepository()
	mockPublisher := mocks.NewMockEventPublisher()
	useCase := NewCreateTodoUseCase(mockRepo, mockPublisher)

	ctx := context.Background()
	input := CreateTodoInput{
		Description: "Test todo",
		DueDate:     time.Now().Add(24 * time.Hour),
		FileID:      "test-file-id",
	}

	todo, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, todo)
	assert.Equal(t, input.Description, todo.Description)
	assert.Equal(t, input.FileID, todo.FileID)
	assert.Equal(t, 1, mockRepo.CreateCallCount())
	assert.Equal(t, 1, mockPublisher.PublishCallCount())
}

func TestCreateTodoUseCase_Execute_EmptyDescription(t *testing.T) {
	mockRepo := mocks.NewMockTodoRepository()
	mockPublisher := mocks.NewMockEventPublisher()
	useCase := NewCreateTodoUseCase(mockRepo, mockPublisher)

	ctx := context.Background()
	input := CreateTodoInput{
		Description: "",
		DueDate:     time.Now().Add(24 * time.Hour),
		FileID:      "test-file-id",
	}

	todo, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, todo)
	assert.Contains(t, err.Error(), "description cannot be empty")
	assert.Equal(t, 0, mockRepo.CreateCallCount())
	assert.Equal(t, 0, mockPublisher.PublishCallCount())
}

func TestCreateTodoUseCase_Execute_ZeroDueDate(t *testing.T) {
	mockRepo := mocks.NewMockTodoRepository()
	mockPublisher := mocks.NewMockEventPublisher()
	useCase := NewCreateTodoUseCase(mockRepo, mockPublisher)

	ctx := context.Background()
	input := CreateTodoInput{
		Description: "Test todo",
		DueDate:     time.Time{},
		FileID:      "test-file-id",
	}

	todo, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, todo)
	assert.Contains(t, err.Error(), "due date cannot be zero")
	assert.Equal(t, 0, mockRepo.CreateCallCount())
	assert.Equal(t, 0, mockPublisher.PublishCallCount())
}

func TestCreateTodoUseCase_Execute_RepositoryError(t *testing.T) {
	mockRepo := mocks.NewMockTodoRepository()
	mockRepo.CreateFunc = func(ctx context.Context, todo *entity.TodoItem) error {
		return errors.New("database error")
	}

	mockPublisher := mocks.NewMockEventPublisher()
	useCase := NewCreateTodoUseCase(mockRepo, mockPublisher)

	ctx := context.Background()
	input := CreateTodoInput{
		Description: "Test todo",
		DueDate:     time.Now().Add(24 * time.Hour),
		FileID:      "test-file-id",
	}

	todo, err := useCase.Execute(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, todo)
	assert.Contains(t, err.Error(), "failed to create todo")
	assert.Equal(t, 1, mockRepo.CreateCallCount())
	assert.Equal(t, 0, mockPublisher.PublishCallCount())
}

func TestCreateTodoUseCase_Execute_PublisherError(t *testing.T) {
	mockRepo := mocks.NewMockTodoRepository()
	mockPublisher := mocks.NewMockEventPublisher()
	mockPublisher.PublishTodoCreatedFunc = func(ctx context.Context, todo *entity.TodoItem) error {
		return errors.New("publisher error")
	}

	useCase := NewCreateTodoUseCase(mockRepo, mockPublisher)

	ctx := context.Background()
	input := CreateTodoInput{
		Description: "Test todo",
		DueDate:     time.Now().Add(24 * time.Hour),
		FileID:      "test-file-id",
	}

	// Publisher error should not fail the operation
	todo, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, todo)
	assert.Equal(t, 1, mockRepo.CreateCallCount())
	assert.Equal(t, 1, mockPublisher.PublishCallCount())
}

func TestCreateTodoUseCase_Execute_WithoutFileID(t *testing.T) {
	mockRepo := mocks.NewMockTodoRepository()
	mockPublisher := mocks.NewMockEventPublisher()
	useCase := NewCreateTodoUseCase(mockRepo, mockPublisher)

	ctx := context.Background()
	input := CreateTodoInput{
		Description: "Test todo",
		DueDate:     time.Now().Add(24 * time.Hour),
		FileID:      "",
	}

	todo, err := useCase.Execute(ctx, input)

	assert.NoError(t, err)
	assert.NotNil(t, todo)
	assert.Equal(t, input.Description, todo.Description)
	assert.Equal(t, "", todo.FileID)
	assert.Equal(t, 1, mockRepo.CreateCallCount())
	assert.Equal(t, 1, mockPublisher.PublishCallCount())
}

