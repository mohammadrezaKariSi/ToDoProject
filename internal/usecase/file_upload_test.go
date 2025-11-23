package usecase

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/mohammadrezaKariSi/ToDoProject/internal/mocks"
	"github.com/stretchr/testify/assert"
)

func TestFileUploadUseCase_Upload_Success(t *testing.T) {
	mockStorage := mocks.NewMockFileStorage()
	useCase := NewFileUploadUseCase(mockStorage)

	ctx := context.Background()
	content := []byte("test file content")
	reader := bytes.NewReader(content)

	fileID, err := useCase.Upload(ctx, reader, "image/jpeg", int64(len(content)))

	assert.NoError(t, err)
	assert.NotEmpty(t, fileID)
	assert.Equal(t, 1, mockStorage.UploadCallCount())
}

func TestFileUploadUseCase_Upload_InvalidContentType(t *testing.T) {
	mockStorage := mocks.NewMockFileStorage()
	useCase := NewFileUploadUseCase(mockStorage)

	ctx := context.Background()
	content := []byte("test file content")
	reader := bytes.NewReader(content)

	fileID, err := useCase.Upload(ctx, reader, "application/exe", int64(len(content)))

	assert.Error(t, err)
	assert.Empty(t, fileID)
	assert.Contains(t, err.Error(), "not allowed")
	assert.Equal(t, 0, mockStorage.UploadCallCount())
}

func TestFileUploadUseCase_Upload_FileTooLarge(t *testing.T) {
	mockStorage := mocks.NewMockFileStorage()
	useCase := NewFileUploadUseCase(mockStorage)

	ctx := context.Background()
	reader := bytes.NewReader([]byte("test"))

	fileID, err := useCase.Upload(ctx, reader, "image/jpeg", MaxFileSize+1)

	assert.Error(t, err)
	assert.Empty(t, fileID)
	assert.Contains(t, err.Error(), "exceeds maximum")
	assert.Equal(t, 0, mockStorage.UploadCallCount())
}

func TestFileUploadUseCase_Upload_InvalidSize(t *testing.T) {
	mockStorage := mocks.NewMockFileStorage()
	useCase := NewFileUploadUseCase(mockStorage)

	ctx := context.Background()
	reader := bytes.NewReader([]byte("test"))

	fileID, err := useCase.Upload(ctx, reader, "image/jpeg", 0)

	assert.Error(t, err)
	assert.Empty(t, fileID)
	assert.Contains(t, err.Error(), "invalid file size")
	assert.Equal(t, 0, mockStorage.UploadCallCount())
}

func TestFileUploadUseCase_Upload_StorageError(t *testing.T) {
	mockStorage := mocks.NewMockFileStorage()
	mockStorage.UploadFunc = func(ctx context.Context, fileID string, reader io.Reader, contentType string, size int64) error {
		return errors.New("storage error")
	}

	useCase := NewFileUploadUseCase(mockStorage)

	ctx := context.Background()
	content := []byte("test file content")
	reader := bytes.NewReader(content)

	fileID, err := useCase.Upload(ctx, reader, "image/jpeg", int64(len(content)))

	assert.Error(t, err)
	assert.Empty(t, fileID)
	assert.Contains(t, err.Error(), "failed to upload file")
	assert.Equal(t, 1, mockStorage.UploadCallCount())
}

func TestFileUploadUseCase_Upload_AllowedContentTypes(t *testing.T) {
	allowedTypes := []string{"image/jpeg", "image/png", "image/gif", "text/plain", "application/pdf"}

	for _, contentType := range allowedTypes {
		t.Run(contentType, func(t *testing.T) {
			mockStorage := mocks.NewMockFileStorage()
			useCase := NewFileUploadUseCase(mockStorage)

			ctx := context.Background()
			content := []byte("test content")
			reader := bytes.NewReader(content)

			fileID, err := useCase.Upload(ctx, reader, contentType, int64(len(content)))

			assert.NoError(t, err)
			assert.NotEmpty(t, fileID)
		})
	}
}

