package main

import (
	"fmt"
	"os"
	"time"

	"auto-message-sender/internal/config"
	"auto-message-sender/internal/core/services"
	"auto-message-sender/internal/infrastructure/db"
	"auto-message-sender/internal/infrastructure/redis"
	"auto-message-sender/internal/infrastructure/scheduler"
	"auto-message-sender/internal/infrastructure/sender"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	cfg := config.LoadConfig()

	dbConn, err := db.ConnectPostgres()
	if err != nil {
		fmt.Println("Failed to connect Postgres:", err)
		os.Exit(1)
	}

	if err := redis.ConnectRedis(); err != nil {
		fmt.Println("Failed to connect Redis:", err)
		os.Exit(1)
	}

	messageRepo := db.NewMessageRepositoryPG(dbConn)
	webhookSender := sender.NewWebhookSender(cfg.WebhookURL)
	sendMessageService := services.NewSendMessageService(messageRepo, webhookSender, cfg.MessageCharLimit)

	s := scheduler.NewScheduler(sendMessageService, 2*time.Minute)
	s.Start()
	defer s.Stop()

	r := gin.Default()

	port := cfg.ServerPort
	if port == "" {
		port = "8081"
	}

	r.Static("/docs", "./docs")
	swaggerURL := fmt.Sprintf("http://localhost:%s/docs/swagger.yaml", port)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL(swaggerURL)))

	api := r.Group("/api")
	{
		api.GET("/sent-messages", func(c *gin.Context) {
			messages, err := messageRepo.GetSent()
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			c.JSON(200, gin.H{"sent_messages": messages})
		})
		api.POST("/start", func(c *gin.Context) {
			s.Start()
			c.JSON(200, gin.H{"message": "scheduler started"})
		})
		api.POST("/stop", func(c *gin.Context) {
			s.Stop()
			c.JSON(200, gin.H{"message": "scheduler stopped"})
		})
	}

	if err := r.Run(":" + port); err != nil {
		fmt.Println("Failed to start server:", err)
	}
}
