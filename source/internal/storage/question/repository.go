package question

import (
	"TestProject/source/internal/entities"
	"context"

	"gorm.io/gorm"
)

type QuestionRepository interface {
	Create(ctx context.Context, text string) (entities.Question, error)
	GetAll(ctx context.Context) ([]entities.Question, error)
	GetByID(ctx context.Context, id int) (entities.Question, error)
	Delete(ctx context.Context, id int) error
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) QuestionRepository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, text string) (entities.Question, error) {
	dto := DTO{
		Text:      text,
		CreatedAt: entities.NewQuestion().CreatedAt,
	}

	err := r.db.WithContext(ctx).Create(&dto).Error
	if err != nil {
		return entities.Question{}, err
	}

	return ToEntity(dto), nil
}

func (r *Repository) GetAll(ctx context.Context) ([]entities.Question, error) {
	var dtos []DTO

	err := r.db.WithContext(ctx).Find(&dtos).Error
	if err != nil {
		return nil, err
	}

	questions := make([]entities.Question, len(dtos))
	for i, dto := range dtos {
		questions[i] = ToEntity(dto)
	}

	return questions, nil
}

func (r *Repository) GetByID(ctx context.Context, id int) (entities.Question, error) {
	var dto DTO

	err := r.db.WithContext(ctx).First(&dto, id).Error
	if err != nil {
		return entities.Question{}, err
	}

	return ToEntity(dto), nil
}

func (r *Repository) Delete(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&DTO{}, id).Error
}
