package handler

import (
	"encoding/json"
	"net/http"

	"github.com/mohammadrezaKariSi/ToDoProject/internal/usecase"
)

// UploadHandler handles file upload requests
type UploadHandler struct {
	useCase *usecase.FileUploadUseCase
}

// NewUploadHandler creates a new UploadHandler
func NewUploadHandler(useCase *usecase.FileUploadUseCase) *UploadHandler {
	return &UploadHandler{
		useCase: useCase,
	}
}

// UploadResponse represents the upload response
type UploadResponse struct {
	FileID string `json:"file_id"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// HandleUpload handles the file upload HTTP request
func (h *UploadHandler) HandleUpload(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form (max 10MB in memory)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to parse form data")
		return
	}

	// Get the file from form data
	file, header, err := r.FormFile("file")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "File is required")
		return
	}
	defer file.Close()

	// Get content type
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Upload file
	fileID, err := h.useCase.Upload(r.Context(), file, contentType, header.Size)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Respond with success
	respondWithJSON(w, http.StatusOK, UploadResponse{FileID: fileID})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, ErrorResponse{Error: message})
}

