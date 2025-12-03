package question

import (
	"TestProject/source/internal/entities"
	"time"
)

type DTO struct {
	ID        int       `gorm:"primaryKey;autoIncrement;column:id"`
	Text      string    `gorm:"type:text;not null;column:text"`
	CreatedAt time.Time `gorm:"not null;column:created_at"`
}

func (DTO) TableName() string {
	return "questions"
}

func ToEntity(dto DTO) entities.Question {
	return entities.Question{
		ID:        dto.ID,
		Text:      dto.Text,
		CreatedAt: dto.CreatedAt,
	}
}

func FromEntity(entity entities.Question) DTO {
	return DTO{
		ID:        entity.ID,
		Text:      entity.Text,
		CreatedAt: entity.CreatedAt,
	}
}
