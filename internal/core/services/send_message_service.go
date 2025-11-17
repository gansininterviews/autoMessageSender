package services

import (
	"auto-message-sender/internal/core/ports"
	"auto-message-sender/internal/infrastructure/redis"
	"fmt"
	"time"
)

type SendMessageService struct {
	repo      ports.MessageRepository
	sender    ports.SenderService
	charLimit int
}

func NewSendMessageService(repo ports.MessageRepository, sender ports.SenderService, charLimit int) *SendMessageService {
	return &SendMessageService{
		repo:      repo,
		sender:    sender,
		charLimit: charLimit,
	}
}

func (s *SendMessageService) SendUnsentMessages() {
	unsentMessages, err := s.repo.GetUnsent(2)
	if err != nil {
		fmt.Println("Failed to get unsent messages:", err)
		return
	}

	for _, msg := range unsentMessages {

		if len(msg.Content) > s.charLimit {
			fmt.Printf(
				"Message %s skipped — content exceeds character limit (%d/%d)\n",
				msg.ID, len(msg.Content), s.charLimit,
			)
			continue
		}

		messageID, err := s.sender.SendMessage(msg)
		if err != nil {
			fmt.Printf("Failed to send message %s: %v\n", msg.ID, err)
			continue
		}

		if err := s.repo.MarkAsSent(msg.ID, messageID); err != nil {
			fmt.Printf("Failed to mark message %s as sent: %v\n", msg.ID, err)
			continue
		}

		key := fmt.Sprintf("%s-%s", msg.ID, messageID)
		if err := redis.CacheMessage(key, time.Now()); err != nil {
			fmt.Printf("Failed to cache message %s: %v\n", msg.ID, err)
		}

		fmt.Printf("Message %s sent successfully\n", msg.ID)
	}
}
