package answers

import (
	"TestProject/source/internal/entities"
	"time"
)

type CreateAnswerRequest struct {
	UserID string `json:"user_id"`
	Text   string `json:"text"`
}

type AnswerResponse struct {
	ID         int    `json:"id"`
	QuestionID int    `json:"question_id"`
	UserID     string `json:"user_id"`
	Text       string `json:"text"`
	CreatedAt  string `json:"created_at"`
}

func EntityToResponse(answer entities.Answer) AnswerResponse {
	return AnswerResponse{
		ID:         answer.ID,
		QuestionID: answer.QuestionID,
		UserID:     answer.UserID,
		Text:       answer.Text,
		CreatedAt:  answer.CreatedAt.Format(time.RFC3339),
	}
}
