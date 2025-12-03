package questions

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func (h *Handlers) GetAllQuestions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := h.logger

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	questions, err := h.questionRepo.GetAll(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "error getting questions", slog.String("error", err.Error()))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	responses := EntitiesToResponse(questions)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
}
