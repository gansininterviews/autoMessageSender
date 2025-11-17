package db

import (
	"context"
	"database/sql"
	"time"

	"auto-message-sender/internal/core/domain"
	"auto-message-sender/internal/core/ports"
)

type MessageRepositoryPG struct {
	db *sql.DB
}

func NewMessageRepositoryPG(db *sql.DB) ports.MessageRepository {
	return &MessageRepositoryPG{db: db}
}

func (r *MessageRepositoryPG) GetUnsent(limit int) ([]domain.Message, error) {
	rows, err := r.db.QueryContext(context.Background(),
		`SELECT id, to_number, content, sent, message_id, sent_at, created_at 
		 FROM messages 
		 WHERE sent=false 
		 ORDER BY created_at ASC 
		 LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []domain.Message
	for rows.Next() {
		var msg domain.Message
		err := rows.Scan(&msg.ID, &msg.ToNumber, &msg.Content, &msg.Sent, &msg.MessageID, &msg.SentAt, &msg.CreatedAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

func (r *MessageRepositoryPG) MarkAsSent(id string, messageID string) error {
	_, err := r.db.ExecContext(context.Background(),
		`UPDATE messages 
		 SET sent=true, message_id=$1, sent_at=$2 
		 WHERE id=$3`,
		messageID, time.Now(), id)
	return err
}

func (r *MessageRepositoryPG) GetSent() ([]domain.Message, error) {
	rows, err := r.db.QueryContext(context.Background(),
		`SELECT id, to_number, content, sent, message_id, sent_at, created_at 
		 FROM messages 
		 WHERE sent=true 
		 ORDER BY sent_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []domain.Message
	for rows.Next() {
		var msg domain.Message
		err := rows.Scan(&msg.ID, &msg.ToNumber, &msg.Content, &msg.Sent, &msg.MessageID, &msg.SentAt, &msg.CreatedAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}
