package answers

import (
	"TestProject/source/internal/application"
	"TestProject/source/internal/entities"
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// Mock repositories
type MockAnswerRepository struct {
	mock.Mock
}

func (m *MockAnswerRepository) Create(ctx context.Context, questionID int, userID, text string) (entities.Answer, error) {
	args := m.Called(ctx, questionID, userID, text)
	if args.Get(0) == nil {
		return entities.Answer{}, args.Error(1)
	}
	return args.Get(0).(entities.Answer), args.Error(1)
}

func (m *MockAnswerRepository) GetByID(ctx context.Context, id int) (entities.Answer, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return entities.Answer{}, args.Error(1)
	}
	return args.Get(0).(entities.Answer), args.Error(1)
}

func (m *MockAnswerRepository) GetByQuestionID(ctx context.Context, questionID int) ([]entities.Answer, error) {
	args := m.Called(ctx, questionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entities.Answer), args.Error(1)
}

func (m *MockAnswerRepository) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type MockQuestionRepository struct {
	mock.Mock
}

func (m *MockQuestionRepository) Create(ctx context.Context, text string) (entities.Question, error) {
	args := m.Called(ctx, text)
	if args.Get(0) == nil {
		return entities.Question{}, args.Error(1)
	}
	return args.Get(0).(entities.Question), args.Error(1)
}

func (m *MockQuestionRepository) GetAll(ctx context.Context) ([]entities.Question, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entities.Question), args.Error(1)
}

func (m *MockQuestionRepository) GetByID(ctx context.Context, id int) (entities.Question, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return entities.Question{}, args.Error(1)
	}
	return args.Get(0).(entities.Question), args.Error(1)
}

func (m *MockQuestionRepository) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestCreateAnswer(t *testing.T) {
	mockAnswerRepo := new(MockAnswerRepository)
	mockQuestionRepo := new(MockQuestionRepository)

	question := entities.Question{
		ID:        1,
		Text:      "Test Question",
		CreatedAt: time.Now(),
	}

	createdAnswer := entities.Answer{
		ID:         1,
		QuestionID: 1,
		UserID:     "user1",
		Text:       "Test Answer",
		CreatedAt:  time.Now(),
	}

	mockQuestionRepo.On("GetByID", mock.Anything, 1).Return(question, nil)
	mockAnswerRepo.On("Create", mock.Anything, 1, "user1", "Test Answer").Return(createdAnswer, nil)

	app := &application.Application{
		AnswerService: application.NewAnswerService(mockAnswerRepo, mockQuestionRepo),
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handlers := &Handlers{
		answerRepo: mockAnswerRepo,
		app:        app,
		logger:     logger,
	}

	requestBody := CreateAnswerRequest{UserID: "user1", Text: "Test Answer"}
	jsonBody, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/questions/1/answers/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlers.CreateAnswer(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	var response AnswerResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Test Answer", response.Text)
	assert.Equal(t, "user1", response.UserID)

	mockAnswerRepo.AssertExpectations(t)
	mockQuestionRepo.AssertExpectations(t)
}

func TestCreateAnswerQuestionNotFound(t *testing.T) {
	mockAnswerRepo := new(MockAnswerRepository)
	mockQuestionRepo := new(MockQuestionRepository)

	mockQuestionRepo.On("GetByID", mock.Anything, 999).Return(entities.Question{}, gorm.ErrRecordNotFound)

	app := &application.Application{
		AnswerService: application.NewAnswerService(mockAnswerRepo, mockQuestionRepo),
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handlers := &Handlers{
		answerRepo: mockAnswerRepo,
		app:        app,
		logger:     logger,
	}

	requestBody := CreateAnswerRequest{UserID: "user1", Text: "Test Answer"}
	jsonBody, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/questions/999/answers/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlers.CreateAnswer(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	mockQuestionRepo.AssertExpectations(t)
}

func TestGetAnswer(t *testing.T) {
	mockAnswerRepo := new(MockAnswerRepository)

	answer := entities.Answer{
		ID:         1,
		QuestionID: 1,
		UserID:     "user1",
		Text:       "Test Answer",
		CreatedAt:  time.Now(),
	}

	mockAnswerRepo.On("GetByID", mock.Anything, 1).Return(answer, nil)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handlers := &Handlers{
		answerRepo: mockAnswerRepo,
		logger:     logger,
	}

	req := httptest.NewRequest(http.MethodGet, "/answers/1", nil)
	w := httptest.NewRecorder()

	handlers.GetAnswer(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	var response AnswerResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Test Answer", response.Text)

	mockAnswerRepo.AssertExpectations(t)
}

func TestDeleteAnswer(t *testing.T) {
	mockAnswerRepo := new(MockAnswerRepository)

	mockAnswerRepo.On("Delete", mock.Anything, 1).Return(nil)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handlers := &Handlers{
		answerRepo: mockAnswerRepo,
		logger:     logger,
	}

	req := httptest.NewRequest(http.MethodDelete, "/answers/1", nil)
	w := httptest.NewRecorder()

	handlers.DeleteAnswer(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)

	mockAnswerRepo.AssertExpectations(t)
}

func TestGetAnswerNotFound(t *testing.T) {
	mockAnswerRepo := new(MockAnswerRepository)

	mockAnswerRepo.On("GetByID", mock.Anything, 999).Return(entities.Answer{}, gorm.ErrRecordNotFound)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handlers := &Handlers{
		answerRepo: mockAnswerRepo,
		logger:     logger,
	}

	req := httptest.NewRequest(http.MethodGet, "/answers/999", nil)
	w := httptest.NewRecorder()

	handlers.GetAnswer(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	mockAnswerRepo.AssertExpectations(t)
}
