package questions

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

func (h *Handlers) GetQuestion(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := h.logger

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Извлекаем ID из пути /questions/{id}
	path := strings.TrimPrefix(r.URL.Path, "/questions/")
	id, err := strconv.Atoi(path)
	if err != nil {
		logger.ErrorContext(ctx, "invalid question id", slog.String("error", err.Error()))
		http.Error(w, "Invalid question id", http.StatusBadRequest)
		return
	}

	question, err := h.questionRepo.GetByID(ctx, id)
	if err != nil {
		logger.ErrorContext(ctx, "error getting question", slog.String("error", err.Error()))

		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "Question not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	answers, err := h.answerRepo.GetByQuestionID(ctx, id)
	if err != nil {
		logger.ErrorContext(ctx, "error getting answers", slog.String("error", err.Error()))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := QuestionWithAnswersToResponse(question, answers)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
