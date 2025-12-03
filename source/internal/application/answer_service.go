package application

import (
	"TestProject/source/internal/entities"
	"TestProject/source/internal/storage/answer"
	"TestProject/source/internal/storage/question"
	"context"
	"errors"

	"gorm.io/gorm"
)

type AnswerService struct {
	answerRepo   answer.AnswerRepository
	questionRepo question.QuestionRepository
}

func NewAnswerService(answerRepo answer.AnswerRepository, questionRepo question.QuestionRepository) *AnswerService {
	return &AnswerService{
		answerRepo:   answerRepo,
		questionRepo: questionRepo,
	}
}

func (s *AnswerService) CreateAnswer(ctx context.Context, questionID int, userID, text string) (entities.Answer, error) {
	_, err := s.questionRepo.GetByID(ctx, questionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entities.Answer{}, errors.New("question not found")
		}
		return entities.Answer{}, err
	}

	return s.answerRepo.Create(ctx, questionID, userID, text)
}
