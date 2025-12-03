package answers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handlers) CreateAnswer(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := h.logger

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Извлекаем ID из пути /questions/{id}/answers/
	path := strings.TrimPrefix(r.URL.Path, "/questions/")
	parts := strings.Split(path, "/answers")
	if len(parts) < 1 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	questionID, err := strconv.Atoi(parts[0])
	if err != nil {
		logger.ErrorContext(ctx, "invalid question id", slog.String("error", err.Error()))
		http.Error(w, "Invalid question id", http.StatusBadRequest)
		return
	}

	var request CreateAnswerRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		logger.ErrorContext(ctx, "error decoding request", slog.String("error", err.Error()))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.UserID == "" || request.Text == "" {
		logger.ErrorContext(ctx, "user_id and text are required")
		http.Error(w, "user_id and text are required", http.StatusBadRequest)
		return
	}

	createdAnswer, err := h.app.AnswerService.CreateAnswer(ctx, questionID, request.UserID, request.Text)
	if err != nil {
		logger.ErrorContext(ctx, "error creating answer", slog.String("error", err.Error()))

		if err.Error() == "question not found" {
			http.Error(w, "Question not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := EntityToResponse(createdAnswer)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
