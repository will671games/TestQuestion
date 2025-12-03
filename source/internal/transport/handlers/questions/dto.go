package questions

import (
	"TestProject/source/internal/entities"
	"time"
)

type CreateQuestionRequest struct {
	Text string `json:"text"`
}

type QuestionResponse struct {
	ID        int    `json:"id"`
	Text      string `json:"text"`
	CreatedAt string `json:"created_at"`
}

type QuestionWithAnswersResponse struct {
	ID        int              `json:"id"`
	Text      string           `json:"text"`
	CreatedAt string           `json:"created_at"`
	Answers   []AnswerResponse `json:"answers"`
}

type AnswerResponse struct {
	ID         int    `json:"id"`
	QuestionID int    `json:"question_id"`
	UserID     string `json:"user_id"`
	Text       string `json:"text"`
	CreatedAt  string `json:"created_at"`
}

func EntityToResponse(question entities.Question) QuestionResponse {
	return QuestionResponse{
		ID:        question.ID,
		Text:      question.Text,
		CreatedAt: question.CreatedAt.Format(time.RFC3339),
	}
}

func EntitiesToResponse(questions []entities.Question) []QuestionResponse {
	responses := make([]QuestionResponse, len(questions))
	for i, question := range questions {
		responses[i] = EntityToResponse(question)
	}
	return responses
}

func AnswerEntityToResponse(answer entities.Answer) AnswerResponse {
	return AnswerResponse{
		ID:         answer.ID,
		QuestionID: answer.QuestionID,
		UserID:     answer.UserID,
		Text:       answer.Text,
		CreatedAt:  answer.CreatedAt.Format(time.RFC3339),
	}
}

func QuestionWithAnswersToResponse(question entities.Question, answers []entities.Answer) QuestionWithAnswersResponse {
	answerResponses := make([]AnswerResponse, len(answers))
	for i, answer := range answers {
		answerResponses[i] = AnswerEntityToResponse(answer)
	}

	return QuestionWithAnswersResponse{
		ID:        question.ID,
		Text:      question.Text,
		CreatedAt: question.CreatedAt.Format(time.RFC3339),
		Answers:   answerResponses,
	}
}
