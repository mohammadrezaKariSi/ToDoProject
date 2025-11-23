package persistence

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/entity"
	"github.com/stretchr/testify/assert"
)

func TestMySQLTodoRepository_Create_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewMySQLTodoRepository(db)

	todo := &entity.TodoItem{
		ID:          uuid.New(),
		Description: "Test todo",
		DueDate:     time.Now(),
		FileID:      "test-file-id",
	}

	mock.ExpectExec("INSERT INTO todo_items").
		WithArgs(todo.ID.String(), todo.Description, todo.DueDate, todo.FileID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), todo)

	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMySQLTodoRepository_Create_Error(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewMySQLTodoRepository(db)

	todo := &entity.TodoItem{
		ID:          uuid.New(),
		Description: "Test todo",
		DueDate:     time.Now(),
		FileID:      "test-file-id",
	}

	mock.ExpectExec("INSERT INTO todo_items").
		WithArgs(todo.ID.String(), todo.Description, todo.DueDate, todo.FileID).
		WillReturnError(assert.AnError)

	err = repo.Create(context.Background(), todo)

	assert.Error(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMySQLTodoRepository_GetByID_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewMySQLTodoRepository(db)

	id := uuid.New()
	dueDate := time.Now()

	rows := sqlmock.NewRows([]string{"id", "description", "due_date", "file_id"}).
		AddRow(id.String(), "Test todo", dueDate, "test-file-id")

	mock.ExpectQuery("SELECT (.+) FROM todo_items WHERE id = ?").
		WithArgs(id.String()).
		WillReturnRows(rows)

	todo, err := repo.GetByID(context.Background(), id.String())

	assert.NoError(t, err)
	assert.NotNil(t, todo)
	assert.Equal(t, id, todo.ID)
	assert.Equal(t, "Test todo", todo.Description)
	assert.Equal(t, "test-file-id", todo.FileID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMySQLTodoRepository_GetByID_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()

	repo := NewMySQLTodoRepository(db)

	id := uuid.New()

	mock.ExpectQuery("SELECT (.+) FROM todo_items WHERE id = ?").
		WithArgs(id.String()).
		WillReturnError(assert.AnError)

	todo, err := repo.GetByID(context.Background(), id.String())

	assert.Error(t, err)
	assert.Nil(t, todo)
	assert.NoError(t, mock.ExpectationsWereMet())
}

