package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/mohammadrezaKariSi/ToDoProject/internal/mocks"
)

func BenchmarkCreateTodoUseCase_Execute(b *testing.B) {
	mockRepo := mocks.NewMockTodoRepository()
	mockPublisher := mocks.NewMockEventPublisher()
	useCase := NewCreateTodoUseCase(mockRepo, mockPublisher)

	ctx := context.Background()
	input := CreateTodoInput{
		Description: "Test todo for benchmarking",
		DueDate:     time.Now().Add(24 * time.Hour),
		FileID:      "test-file-id",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = useCase.Execute(ctx, input)
	}
}

func BenchmarkCreateTodoUseCase_Execute_WithoutFileID(b *testing.B) {
	mockRepo := mocks.NewMockTodoRepository()
	mockPublisher := mocks.NewMockEventPublisher()
	useCase := NewCreateTodoUseCase(mockRepo, mockPublisher)

	ctx := context.Background()
	input := CreateTodoInput{
		Description: "Test todo for benchmarking",
		DueDate:     time.Now().Add(24 * time.Hour),
		FileID:      "",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = useCase.Execute(ctx, input)
	}
}

func BenchmarkCreateTodoUseCase_Execute_Validation(b *testing.B) {
	mockRepo := mocks.NewMockTodoRepository()
	mockPublisher := mocks.NewMockEventPublisher()
	useCase := NewCreateTodoUseCase(mockRepo, mockPublisher)

	ctx := context.Background()
	input := CreateTodoInput{
		Description: "", // Invalid: empty description
		DueDate:     time.Now().Add(24 * time.Hour),
		FileID:      "test-file-id",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = useCase.Execute(ctx, input)
	}
}

