package api

import (
	"auto-message-sender/internal/api/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(messageHandler *handlers.MessageHandler, schedulerHandler *handlers.SchedulerHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/sent-messages", messageHandler.GetSentMessages)
	r.POST("/scheduler/start", schedulerHandler.Start)
	r.POST("/scheduler/stop", schedulerHandler.Stop)

	return r
}
