package ports

import "auto-message-sender/internal/core/domain"

type SenderService interface {
	SendMessage(msg domain.Message) (string, error)
}
