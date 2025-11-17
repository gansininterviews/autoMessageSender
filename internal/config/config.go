package config

import (
	"fmt"
	"log"
	"os"
)

type Config struct {
	ServerPort       string
	PostgresURL      string
	RedisAddr        string
	RedisPassword    string
	WebhookURL       string
	MessageCharLimit int
}

func LoadConfig() *Config {
	port := getEnv("SERVER_PORT", "8080")
	postgresURL := getEnv("POSTGRES_URL", "postgres://postgres:postgres@localhost:5432/messages_db?sslmode=disable")
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "mysecretpassword")
	webhookURL := getEnv("WEBHOOK_URL", "https://webhook.site/52d7707b-f689-4ec7-8470-90c98f75bcd5")
	charLimit := getEnvAsInt("MESSAGE_CHAR_LIMIT", 160)

	return &Config{
		ServerPort:       port,
		PostgresURL:      postgresURL,
		RedisAddr:        redisAddr,
		RedisPassword:    redisPassword,
		WebhookURL:       webhookURL,
		MessageCharLimit: charLimit,
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt(name string, defaultVal int) int {
	if valStr, exists := os.LookupEnv(name); exists {
		var val int
		_, err := fmt.Sscanf(valStr, "%d", &val)
		if err == nil {
			return val
		}
		log.Printf("Invalid %s value, using default: %d\n", name, defaultVal)
	}
	return defaultVal
}
