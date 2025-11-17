package sender

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"auto-message-sender/internal/core/domain"
)

type WebhookSender struct {
	url string
}

func NewWebhookSender(url string) *WebhookSender {
	return &WebhookSender{url: url}
}

func (w *WebhookSender) SendMessage(msg domain.Message) (string, error) {
	payload := map[string]string{
		"to":      msg.ToNumber,
		"content": msg.Content,
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", w.url, bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var res struct {
		Message   string `json:"message"`
		MessageID string `json:"messageId"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}

	fmt.Println("Webhook response:", res)

	return res.MessageID, nil
}
