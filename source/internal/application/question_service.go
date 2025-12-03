package application

import (
	"TestProject/source/internal/storage/answer"
	"TestProject/source/internal/storage/question"
	"context"
	"errors"

	"gorm.io/gorm"
)

type QuestionService struct {
	questionRepo question.QuestionRepository
	answerRepo   answer.AnswerRepository
}

func NewQuestionService(questionRepo question.QuestionRepository, answerRepo answer.AnswerRepository) *QuestionService {
	return &QuestionService{
		questionRepo: questionRepo,
		answerRepo:   answerRepo,
	}
}

func (s *QuestionService) DeleteQuestion(ctx context.Context, id int) error {
	_, err := s.questionRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("question not found")
		}
		return err
	}

	// Каскадное удаление ответов происходит автоматически на уровне БД (ON DELETE CASCADE)
	return s.questionRepo.Delete(ctx, id)
}
