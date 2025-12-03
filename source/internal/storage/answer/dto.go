package answer

import (
	"TestProject/source/internal/entities"
	"time"
)

type DTO struct {
	ID         int       `gorm:"primaryKey;autoIncrement;column:id"`
	QuestionID int       `gorm:"not null;index;column:question_id"`
	UserID     string    `gorm:"type:varchar(255);not null;column:user_id"`
	Text       string    `gorm:"type:text;not null;column:text"`
	CreatedAt  time.Time `gorm:"not null;column:created_at"`
}

func (DTO) TableName() string {
	return "answers"
}

func ToEntity(dto DTO) entities.Answer {
	return entities.Answer{
		ID:         dto.ID,
		QuestionID: dto.QuestionID,
		UserID:     dto.UserID,
		Text:       dto.Text,
		CreatedAt:  dto.CreatedAt,
	}
}

func FromEntity(entity entities.Answer) DTO {
	return DTO{
		ID:         entity.ID,
		QuestionID: entity.QuestionID,
		UserID:     entity.UserID,
		Text:       entity.Text,
		CreatedAt:  entity.CreatedAt,
	}
}
