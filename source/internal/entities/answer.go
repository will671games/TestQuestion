package entities

import "time"

type Answer struct {
	ID         int       `json:"id"`
	QuestionID int       `json:"question_id"`
	UserID     string    `json:"user_id"`
	Text       string    `json:"text"`
	CreatedAt  time.Time `json:"created_at"`
}

func NewAnswer() Answer {
	return Answer{
		CreatedAt: time.Now(),
	}
}
