package handlers

import (
	"net/http"

	"auto-message-sender/internal/infrastructure/scheduler"

	"github.com/gin-gonic/gin"
)

type SchedulerHandler struct {
	Scheduler *scheduler.Scheduler
}

func NewSchedulerHandler(s *scheduler.Scheduler) *SchedulerHandler {
	return &SchedulerHandler{Scheduler: s}
}

func (h *SchedulerHandler) Start(c *gin.Context) {
	h.Scheduler.Start()
	c.JSON(http.StatusOK, gin.H{"message": "scheduler started"})
}

func (h *SchedulerHandler) Stop(c *gin.Context) {
	h.Scheduler.Stop()
	c.JSON(http.StatusOK, gin.H{"message": "scheduler stopped"})
}
