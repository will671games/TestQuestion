package questions

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handlers) DeleteQuestion(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := h.logger

	if r.Method != http.MethodDelete {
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

	err = h.app.QuestionService.DeleteQuestion(ctx, id)
	if err != nil {
		logger.ErrorContext(ctx, "error deleting question", slog.String("error", err.Error()))

		if err.Error() == "question not found" {
			http.Error(w, "Question not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
