package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/mohammadrezaKariSi/ToDoProject/internal/usecase"
)

// TodoHandler handles todo-related requests
type TodoHandler struct {
	useCase *usecase.TodoUseCase
}

// NewTodoHandler creates a new TodoHandler
func NewTodoHandler(useCase *usecase.TodoUseCase) *TodoHandler {
	return &TodoHandler{
		useCase: useCase,
	}
}

// CreateTodoRequest represents the request body for creating a todo
type CreateTodoRequest struct {
	Description string `json:"description"`
	DueDate     string `json:"due_date"` // ISO 8601 format
	FileID      string `json:"file_id,omitempty"`
}

// TodoResponse represents the response for creating a todo
type TodoResponse struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	DueDate     string `json:"due_date"`
	FileID      string `json:"file_id"`
}

// TodoListResponse represents the response for getting a list of todos
type TodoListResponse struct {
	Todos []TodoResponse `json:"todos"`
}

// HandleCreateTodo handles the create todo HTTP request
func (h *TodoHandler) HandleCreateTodo(w http.ResponseWriter, r *http.Request) {
	var req CreateTodoRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Parse due date
	dueDate, err := time.Parse(time.RFC3339, req.DueDate)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid due_date format, expected ISO 8601")
		return
	}

	// Execute use case
	input := usecase.CreateTodoInput{
		Description: req.Description,
		DueDate:     dueDate,
		FileID:      req.FileID,
	}

	todo, err := h.useCase.Execute(r.Context(), input)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Build response
	response := TodoResponse{
		ID:          todo.ID.String(),
		Description: todo.Description,
		DueDate:     todo.DueDate.Format(time.RFC3339),
		FileID:      todo.FileID,
	}

	respondWithJSON(w, http.StatusCreated, response)
}

// HandleCreateTodo handles the create todo HTTP request
func (h *TodoHandler) HandleGetListTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.useCase.GetAllTodos(r.Context())
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	todoListResponse := TodoListResponse{
		Todos: []TodoResponse{},
	}

	for _, todo := range todos {
		todoListResponse.Todos = append(todoListResponse.Todos, TodoResponse{
			ID:          todo.ID.String(),
			Description: todo.Description,
			DueDate:     todo.DueDate.Format(time.RFC3339),
			FileID:      todo.FileID,
		})
	}

	respondWithJSON(w, http.StatusCreated, todoListResponse)
}
