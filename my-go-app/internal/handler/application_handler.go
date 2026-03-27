package handler

import (
	"strconv"

	"my-go-app/internal/service"

	"github.com/gin-gonic/gin"
)

type ApplicationHandler struct {
	s *service.ApplicationService
}

func NewApplicationHandler(s *service.ApplicationService) *ApplicationHandler {
	return &ApplicationHandler{s: s}
}

func (h *ApplicationHandler) Apply(c *gin.Context) {
	var req struct {
		StudentID int64 `json:"student_id"`
		TopicID   int64 `json:"topic_id"`
	}

	c.BindJSON(&req)
	app, err := h.s.Apply(req.StudentID, req.TopicID)

	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, app)
}

func (h *ApplicationHandler) Approve(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	h.s.Approve(id)
	c.Status(200)
}
