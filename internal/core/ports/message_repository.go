package ports

import "auto-message-sender/internal/core/domain"

type MessageRepository interface {
	GetUnsent(limit int) ([]domain.Message, error)
	MarkAsSent(id string, messageID string) error
	GetSent() ([]domain.Message, error)
}
