package entities

import "time"

type Question struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

func NewQuestion() Question {
	return Question{
		CreatedAt: time.Now(),
	}
}
