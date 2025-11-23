package usecase

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/google/uuid"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/service"
)

const (
	MaxFileSize = 10 * 1024 * 1024 // 10 MB
)

var allowedContentTypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/gif":       true,
	"text/plain":      true,
	"application/pdf": true,
}

// FileUploadUseCase handles file upload operations
type FileUploadUseCase struct {
	fileStorage service.FileStorage
}

// NewFileUploadUseCase creates a new FileUploadUseCase
func NewFileUploadUseCase(fileStorage service.FileStorage) *FileUploadUseCase {
	return &FileUploadUseCase{
		fileStorage: fileStorage,
	}
}

// Upload validates and uploads a file, returning the fileID
func (uc *FileUploadUseCase) Upload(ctx context.Context, reader io.Reader, contentType string, size int64) (string, error) {
	// Validate file size
	if size > MaxFileSize {
		return "", fmt.Errorf("file size exceeds maximum allowed size of %d bytes", MaxFileSize)
	}

	if size <= 0 {
		return "", fmt.Errorf("invalid file size")
	}

	// Validate content type
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	if !allowedContentTypes[contentType] {
		return "", fmt.Errorf("content type %s is not allowed", contentType)
	}

	// Generate unique file ID
	fileID := uuid.New().String()

	// Upload to storage
	if err := uc.fileStorage.Upload(ctx, fileID, reader, contentType, size); err != nil {
		return "", fmt.Errorf("failed to upload file: %w", err)
	}

	return fileID, nil
}

