package entity

import (
	"time"

	"github.com/google/uuid"
)

// TodoItem represents a todo item entity
type TodoItem struct {
	ID          uuid.UUID
	Description string
	DueDate     time.Time
	FileID      string
}

// NewTodoItem creates a new TodoItem with generated UUID
func NewTodoItem(description string, dueDate time.Time, fileID string) *TodoItem {
	return &TodoItem{
		ID:          uuid.New(),
		Description: description,
		DueDate:     dueDate,
		FileID:      fileID,
	}
}

