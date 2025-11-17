package handlers

import (
	"net/http"

	"auto-message-sender/internal/core/ports"

	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	MessageRepo ports.MessageRepository
}

func NewMessageHandler(repo ports.MessageRepository) *MessageHandler {
	return &MessageHandler{MessageRepo: repo}
}

func (h *MessageHandler) GetSentMessages(c *gin.Context) {
	messages, err := h.MessageRepo.GetSent()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sent_messages": messages,
	})
}
