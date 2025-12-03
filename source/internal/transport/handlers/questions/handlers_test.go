package questions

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

func TestGetAllQuestions(t *testing.T) {
	mockQuestionRepo := new(MockQuestionRepository)
	mockAnswerRepo := new(MockAnswerRepository)

	questions := []entities.Question{
		{ID: 1, Text: "Test Question 1", CreatedAt: time.Now()},
		{ID: 2, Text: "Test Question 2", CreatedAt: time.Now()},
	}

	mockQuestionRepo.On("GetAll", mock.Anything).Return(questions, nil)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handlers := &Handlers{
		questionRepo: mockQuestionRepo,
		answerRepo:   mockAnswerRepo,
		logger:       logger,
	}

	req := httptest.NewRequest(http.MethodGet, "/questions/", nil)
	w := httptest.NewRecorder()

	handlers.GetAllQuestions(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	var response []QuestionResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Len(t, response, 2)
	assert.Equal(t, "Test Question 1", response[0].Text)

	mockQuestionRepo.AssertExpectations(t)
}

func TestCreateQuestion(t *testing.T) {
	mockQuestionRepo := new(MockQuestionRepository)
	mockAnswerRepo := new(MockAnswerRepository)

	createdQuestion := entities.Question{
		ID:        1,
		Text:      "New Question",
		CreatedAt: time.Now(),
	}

	mockQuestionRepo.On("Create", mock.Anything, "New Question").Return(createdQuestion, nil)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handlers := &Handlers{
		questionRepo: mockQuestionRepo,
		answerRepo:   mockAnswerRepo,
		logger:       logger,
	}

	requestBody := CreateQuestionRequest{Text: "New Question"}
	jsonBody, _ := json.Marshal(requestBody)

	req := httptest.NewRequest(http.MethodPost, "/questions/", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlers.CreateQuestion(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	var response QuestionResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "New Question", response.Text)

	mockQuestionRepo.AssertExpectations(t)
}

func TestGetQuestion(t *testing.T) {
	mockQuestionRepo := new(MockQuestionRepository)
	mockAnswerRepo := new(MockAnswerRepository)

	question := entities.Question{
		ID:        1,
		Text:      "Test Question",
		CreatedAt: time.Now(),
	}

	answers := []entities.Answer{
		{ID: 1, QuestionID: 1, UserID: "user1", Text: "Answer 1", CreatedAt: time.Now()},
	}

	mockQuestionRepo.On("GetByID", mock.Anything, 1).Return(question, nil)
	mockAnswerRepo.On("GetByQuestionID", mock.Anything, 1).Return(answers, nil)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handlers := &Handlers{
		questionRepo: mockQuestionRepo,
		answerRepo:   mockAnswerRepo,
		logger:       logger,
	}

	req := httptest.NewRequest(http.MethodGet, "/questions/1", nil)
	w := httptest.NewRecorder()

	handlers.GetQuestion(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	var response QuestionWithAnswersResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Test Question", response.Text)
	assert.Len(t, response.Answers, 1)

	mockQuestionRepo.AssertExpectations(t)
	mockAnswerRepo.AssertExpectations(t)
}

func TestDeleteQuestion(t *testing.T) {
	mockQuestionRepo := new(MockQuestionRepository)
	mockAnswerRepo := new(MockAnswerRepository)

	question := entities.Question{
		ID:        1,
		Text:      "Test Question",
		CreatedAt: time.Now(),
	}

	mockQuestionRepo.On("GetByID", mock.Anything, 1).Return(question, nil)
	mockQuestionRepo.On("Delete", mock.Anything, 1).Return(nil)

	app := &application.Application{
		QuestionService: application.NewQuestionService(mockQuestionRepo, mockAnswerRepo),
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handlers := &Handlers{
		questionRepo: mockQuestionRepo,
		answerRepo:   mockAnswerRepo,
		app:          app,
		logger:       logger,
	}

	req := httptest.NewRequest(http.MethodDelete, "/questions/1", nil)
	w := httptest.NewRecorder()

	handlers.DeleteQuestion(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)

	mockQuestionRepo.AssertExpectations(t)
	mockAnswerRepo.AssertExpectations(t)
}

func TestGetQuestionNotFound(t *testing.T) {
	mockQuestionRepo := new(MockQuestionRepository)
	mockAnswerRepo := new(MockAnswerRepository)

	mockQuestionRepo.On("GetByID", mock.Anything, 999).Return(entities.Question{}, gorm.ErrRecordNotFound)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handlers := &Handlers{
		questionRepo: mockQuestionRepo,
		answerRepo:   mockAnswerRepo,
		logger:       logger,
	}

	req := httptest.NewRequest(http.MethodGet, "/questions/999", nil)
	w := httptest.NewRecorder()

	handlers.GetQuestion(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	mockQuestionRepo.AssertExpectations(t)
}
