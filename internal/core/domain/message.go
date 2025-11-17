package domain

import "time"

type Message struct {
	ID        string     `json:"id"`
	ToNumber  string     `json:"to"`
	Content   string     `json:"content"`
	Sent      bool       `json:"sent"`
	MessageID *string    `json:"message_id"`
	SentAt    *time.Time `json:"sent_at"`
	CreatedAt time.Time  `json:"created_at"`
}
