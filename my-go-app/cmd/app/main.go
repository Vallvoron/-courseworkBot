package main

import (
	"my-go-app/internal/handler"
	"my-go-app/internal/repository"
	"my-go-app/internal/router"
	"my-go-app/internal/service"
)

func main() {
	topicRepo := repository.NewTopicRepo()
	appRepo := repository.NewApplicationRepo()

	topicService := service.NewTopicService(topicRepo)
	appService := service.NewApplicationService(appRepo, topicRepo)

	topicHandler := handler.NewTopicHandler(topicService)
	appHandler := handler.NewApplicationHandler(appService)

	r := router.SetupRouter(topicHandler, appHandler)
	r.Run(":8080")
}
