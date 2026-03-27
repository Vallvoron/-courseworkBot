package service

import (
	"my-go-app/internal/domain"
	"my-go-app/internal/repository"
)

type TopicService struct {
	repo repository.TopicRepository
}

func NewTopicService(r repository.TopicRepository) *TopicService {
	return &TopicService{repo: r}
}

func (s *TopicService) Create(title, desc string, teacherID int64) domain.Topic {
	return s.repo.Create(domain.Topic{
		Title:       title,
		Description: desc,
		TeacherID:   teacherID,
		Status:      domain.Available,
	})
}

func (s *TopicService) GetAll() []domain.Topic {
	return s.repo.GetAll()
}
