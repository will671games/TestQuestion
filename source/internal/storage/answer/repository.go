package answer

import (
	"TestProject/source/internal/entities"
	"context"

	"gorm.io/gorm"
)

type AnswerRepository interface {
	Create(ctx context.Context, questionID int, userID, text string) (entities.Answer, error)
	GetByID(ctx context.Context, id int) (entities.Answer, error)
	GetByQuestionID(ctx context.Context, questionID int) ([]entities.Answer, error)
	Delete(ctx context.Context, id int) error
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) AnswerRepository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, questionID int, userID, text string) (entities.Answer, error) {
	dto := DTO{
		QuestionID: questionID,
		UserID:     userID,
		Text:       text,
		CreatedAt:  entities.NewAnswer().CreatedAt,
	}

	err := r.db.WithContext(ctx).Create(&dto).Error
	if err != nil {
		return entities.Answer{}, err
	}

	return ToEntity(dto), nil
}

func (r *Repository) GetByID(ctx context.Context, id int) (entities.Answer, error) {
	var dto DTO

	err := r.db.WithContext(ctx).First(&dto, id).Error
	if err != nil {
		return entities.Answer{}, err
	}

	return ToEntity(dto), nil
}

func (r *Repository) GetByQuestionID(ctx context.Context, questionID int) ([]entities.Answer, error) {
	var dtos []DTO

	err := r.db.WithContext(ctx).Where("question_id = ?", questionID).Find(&dtos).Error
	if err != nil {
		return nil, err
	}

	answers := make([]entities.Answer, len(dtos))
	for i, dto := range dtos {
		answers[i] = ToEntity(dto)
	}

	return answers, nil
}

func (r *Repository) Delete(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&DTO{}, id).Error
}
