package questions

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func (h *Handlers) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := h.logger

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request CreateQuestionRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		logger.ErrorContext(ctx, "error decoding request", slog.String("error", err.Error()))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.Text == "" {
		logger.ErrorContext(ctx, "text is required")
		http.Error(w, "text is required", http.StatusBadRequest)
		return
	}

	createdQuestion, err := h.questionRepo.Create(ctx, request.Text)
	if err != nil {
		logger.ErrorContext(ctx, "error creating question", slog.String("error", err.Error()))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := EntityToResponse(createdQuestion)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
