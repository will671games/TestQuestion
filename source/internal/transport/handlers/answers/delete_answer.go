package answers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

func (h *Handlers) DeleteAnswer(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := h.logger

	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Извлекаем ID из пути /answers/{id}
	path := strings.TrimPrefix(r.URL.Path, "/answers/")
	id, err := strconv.Atoi(path)
	if err != nil {
		logger.ErrorContext(ctx, "invalid answer id", slog.String("error", err.Error()))
		http.Error(w, "Invalid answer id", http.StatusBadRequest)
		return
	}

	err = h.answerRepo.Delete(ctx, id)
	if err != nil {
		logger.ErrorContext(ctx, "error deleting answer", slog.String("error", err.Error()))

		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "Answer not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
