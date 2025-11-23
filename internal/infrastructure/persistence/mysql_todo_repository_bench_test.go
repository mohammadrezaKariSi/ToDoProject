package persistence

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/entity"
)

func BenchmarkMySQLTodoRepository_Create(b *testing.B) {
	db, mock, err := sqlmock.New()
	if err != nil {
		b.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewMySQLTodoRepository(db)

	todo := &entity.TodoItem{
		ID:          uuid.New(),
		Description: "Test todo for benchmarking",
		DueDate:     time.Now(),
		FileID:      "test-file-id",
	}

	mock.ExpectExec("INSERT INTO todo_items").
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Pre-define expectations for all iterations
	for i := 0; i < b.N-1; i++ {
		mock.ExpectExec("INSERT INTO todo_items").
			WillReturnResult(sqlmock.NewResult(1, 1))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.Create(context.Background(), todo)
	}
}

func BenchmarkMySQLTodoRepository_GetByID(b *testing.B) {
	db, mock, err := sqlmock.New()
	if err != nil {
		b.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewMySQLTodoRepository(db)

	id := uuid.New()
	dueDate := time.Now()

	rows := sqlmock.NewRows([]string{"id", "description", "due_date", "file_id"}).
		AddRow(id.String(), "Test todo", dueDate, "test-file-id")

	mock.ExpectQuery("SELECT (.+) FROM todo_items WHERE id = ?").
		WillReturnRows(rows)

	// Pre-define expectations for all iterations
	for i := 0; i < b.N-1; i++ {
		rows := sqlmock.NewRows([]string{"id", "description", "due_date", "file_id"}).
			AddRow(id.String(), "Test todo", dueDate, "test-file-id")
		mock.ExpectQuery("SELECT (.+) FROM todo_items WHERE id = ?").
			WillReturnRows(rows)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.GetByID(context.Background(), id.String())
	}
}

