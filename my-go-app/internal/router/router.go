package router

import (
	"my-go-app/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(t *handler.TopicHandler, a *handler.ApplicationHandler) *gin.Engine {
	r := gin.Default()

	r.POST("/topics", t.Create)
	r.GET("/topics", t.GetAll)

	r.POST("/applications", a.Apply)
	r.POST("/applications/:id/approve", a.Approve)

	return r
}
