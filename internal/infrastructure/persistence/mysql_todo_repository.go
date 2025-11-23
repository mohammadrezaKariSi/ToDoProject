package persistence

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/mohammadrezaKariSi/ToDoProject/internal/domain/entity"
)

// MySQLTodoRepository implements TodoRepository using MySQL
type MySQLTodoRepository struct {
	db *sql.DB
}

// NewMySQLTodoRepository creates a new MySQLTodoRepository
func NewMySQLTodoRepository(db *sql.DB) *MySQLTodoRepository {
	return &MySQLTodoRepository{
		db: db,
	}
}

// Create inserts a new TodoItem into the database
func (r *MySQLTodoRepository) Create(ctx context.Context, todo *entity.TodoItem) error {
	query := `
		INSERT INTO todo_items (id, description, due_date, file_id)
		VALUES (?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(ctx, query, todo.ID.String(), todo.Description, todo.DueDate, todo.FileID)
	if err != nil {
		return fmt.Errorf("failed to insert todo item: %w", err)
	}

	return nil
}

// GetByID retrieves a TodoItem by its ID
func (r *MySQLTodoRepository) GetByID(ctx context.Context, id string) (*entity.TodoItem, error) {
	query := `
		SELECT id, description, due_date, file_id
		FROM todo_items
		WHERE id = ?
	`

	var todo entity.TodoItem
	var idStr string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&idStr,
		&todo.Description,
		&todo.DueDate,
		&todo.FileID,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("todo item not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query todo item: %w", err)
	}

	todo.ID, err = uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse UUID: %w", err)
	}

	return &todo, nil
}

// GetAll retrieves all TodoItems from the database
func (r *MySQLTodoRepository) GetAllTodos(ctx context.Context) ([]*entity.TodoItem, error) {
	query := `
		SELECT id, description, due_date, file_id
		FROM todo_items
		ORDER BY due_date ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query todo items: %w", err)
	}
	defer rows.Close()

	var todos []*entity.TodoItem

	for rows.Next() {
		var todo entity.TodoItem
		var idStr string

		err := rows.Scan(
			&idStr,
			&todo.Description,
			&todo.DueDate,
			&todo.FileID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan todo item: %w", err)
		}

		todo.ID, err = uuid.Parse(idStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse UUID: %w", err)
		}

		todos = append(todos, &todo)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over rows: %w", err)
	}

	return todos, nil
}
