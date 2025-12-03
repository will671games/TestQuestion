package application

import (
	"TestProject/source/internal/storage/answer"
	"TestProject/source/internal/storage/question"

	"go.uber.org/fx"
)

type Application struct {
	QuestionService *QuestionService
	AnswerService   *AnswerService
}

func NewApplication(
	questionRepo question.QuestionRepository,
	answerRepo answer.AnswerRepository,
) *Application {
	return &Application{
		QuestionService: NewQuestionService(questionRepo, answerRepo),
		AnswerService:   NewAnswerService(answerRepo, questionRepo),
	}
}

var Module = fx.Module("application",
	fx.Provide(
		question.NewRepository,
		answer.NewRepository,
		NewQuestionService,
		NewAnswerService,
		NewApplication,
	),
)
