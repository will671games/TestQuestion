package questions

import (
	"TestProject/source/internal/application"
	"TestProject/source/internal/storage/answer"
	"TestProject/source/internal/storage/question"
	"log/slog"

	"go.uber.org/fx"
)

const moduleName = "questions_handler"

var Module = fx.Module(
	moduleName,
	fx.Provide(
		NewHandlers,
	),
	fx.Decorate(
		func(log *slog.Logger) *slog.Logger {
			return log.With("module", moduleName)
		},
	),
)

type Handlers struct {
	questionRepo question.QuestionRepository
	answerRepo   answer.AnswerRepository
	app          *application.Application
	logger       *slog.Logger
}

func NewHandlers(
	questionRepo question.QuestionRepository,
	answerRepo answer.AnswerRepository,
	app *application.Application,
	logger *slog.Logger,
) *Handlers {
	return &Handlers{
		questionRepo: questionRepo,
		answerRepo:   answerRepo,
		app:          app,
		logger:       logger,
	}
}
