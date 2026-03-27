package handler

import (
	"my-go-app/internal/service"

	"github.com/gin-gonic/gin"
)

type TopicHandler struct {
	s *service.TopicService
}

func NewTopicHandler(s *service.TopicService) *TopicHandler {
	return &TopicHandler{s: s}
}

func (h *TopicHandler) Create(c *gin.Context) {
	var req struct {
		Title     string `json:"title"`
		Desc      string `json:"desc"`
		TeacherID int64  `json:"teacher_id"`
	}

	c.BindJSON(&req)
	t := h.s.Create(req.Title, req.Desc, req.TeacherID)
	c.JSON(201, t)
}

func (h *TopicHandler) GetAll(c *gin.Context) {
	c.JSON(200, h.s.GetAll())
}
