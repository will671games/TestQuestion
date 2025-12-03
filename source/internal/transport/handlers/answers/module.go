package answers

import (
	"TestProject/source/internal/application"
	"TestProject/source/internal/storage/answer"
	"log/slog"

	"go.uber.org/fx"
)

const moduleName = "answers_handler"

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
	answerRepo answer.AnswerRepository
	app        *application.Application
	logger     *slog.Logger
}

func NewHandlers(
	answerRepo answer.AnswerRepository,
	app *application.Application,
	logger *slog.Logger,
) *Handlers {
	return &Handlers{
		answerRepo: answerRepo,
		app:        app,
		logger:     logger,
	}
}
