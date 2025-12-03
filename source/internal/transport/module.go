package transport

import (
	"TestProject/source/internal/transport/handlers/answers"
	"TestProject/source/internal/transport/handlers/questions"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"go.uber.org/fx"
)

var Module = fx.Module("transport",
	questions.Module,
	answers.Module,
	fx.Provide(
		NewHTTPServer,
	),
	fx.Invoke(StartServer),
)

func NewHTTPServer(
	questionHandlers *questions.Handlers,
	answerHandlers *answers.Handlers,
	logger *slog.Logger,
) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/questions/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		method := r.Method

		if method == http.MethodGet && path == "/questions/" {
			questionHandlers.GetAllQuestions(w, r)
			return
		}

		if method == http.MethodPost && path == "/questions/" {
			questionHandlers.CreateQuestion(w, r)
			return
		}

		if method == http.MethodPost && strings.Contains(path, "/answers/") {
			answerHandlers.CreateAnswer(w, r)
			return
		}

		if method == http.MethodGet && strings.HasPrefix(path, "/questions/") && path != "/questions/" && !strings.Contains(path, "/answers") {
			questionHandlers.GetQuestion(w, r)
			return
		}

		if method == http.MethodDelete && strings.HasPrefix(path, "/questions/") && path != "/questions/" && !strings.Contains(path, "/answers") {
			questionHandlers.DeleteQuestion(w, r)
			return
		}

		http.NotFound(w, r)
	})

	mux.HandleFunc("/answers/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/answers/") && r.URL.Path != "/answers/" {
			answerHandlers.GetAnswer(w, r)
			return
		}

		if r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/answers/") && r.URL.Path != "/answers/" {
			answerHandlers.DeleteAnswer(w, r)
			return
		}

		http.NotFound(w, r)
	})

	handler := loggingMiddleware(mux, logger)

	return &http.Server{
		Handler: handler,
	}
}

func loggingMiddleware(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		duration := time.Since(start)
		logger.Info("HTTP request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", wrapped.statusCode),
			slog.Duration("duration", duration),
		)
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func StartServer(server *http.Server, cfg *HttpConfig, logger *slog.Logger) {
	server.Addr = ":" + cfg.Port
	logger.Info("Starting server", slog.String("addr", server.Addr))

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed", slog.String("error", err.Error()))
		}
	}()
}

type HttpConfig struct {
	Port string
}
