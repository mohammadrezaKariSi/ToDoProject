package usecase

import (
	"bytes"
	"context"
	"testing"

	"github.com/mohammadrezaKariSi/ToDoProject/internal/mocks"
)

func BenchmarkFileUploadUseCase_Upload(b *testing.B) {
	mockStorage := mocks.NewMockFileStorage()
	useCase := NewFileUploadUseCase(mockStorage)

	ctx := context.Background()
	content := []byte("test file content for benchmarking purposes")
	contentType := "image/jpeg"
	size := int64(len(content))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reader := bytes.NewReader(content)
		_, _ = useCase.Upload(ctx, reader, contentType, size)
	}
}

func BenchmarkFileUploadUseCase_Upload_LargeFile(b *testing.B) {
	mockStorage := mocks.NewMockFileStorage()
	useCase := NewFileUploadUseCase(mockStorage)

	ctx := context.Background()
	// Create a 1MB file content
	content := make([]byte, 1024*1024)
	for i := range content {
		content[i] = byte(i % 256)
	}
	contentType := "image/jpeg"
	size := int64(len(content))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reader := bytes.NewReader(content)
		_, _ = useCase.Upload(ctx, reader, contentType, size)
	}
}

func BenchmarkFileUploadUseCase_Upload_Validation(b *testing.B) {
	mockStorage := mocks.NewMockFileStorage()
	useCase := NewFileUploadUseCase(mockStorage)

	ctx := context.Background()
	content := []byte("test")
	contentType := "application/exe" // Invalid content type

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reader := bytes.NewReader(content)
		_, _ = useCase.Upload(ctx, reader, contentType, int64(len(content)))
	}
}

