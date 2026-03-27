package service

import (
	"errors"
	"my-go-app/internal/domain"
	"my-go-app/internal/repository"
)

type ApplicationService struct {
	appRepo   repository.ApplicationRepository
	topicRepo repository.TopicRepository
}

func NewApplicationService(a repository.ApplicationRepository, t repository.TopicRepository) *ApplicationService {
	return &ApplicationService{appRepo: a, topicRepo: t}
}

func (s *ApplicationService) Apply(studentID, topicID int64) (domain.Application, error) {
	topic, ok := s.topicRepo.GetByID(topicID)
	if !ok || topic.Status != domain.Available {
		return domain.Application{}, errors.New("not available")
	}

	app := s.appRepo.Create(domain.Application{
		StudentID: studentID,
		TopicID:   topicID,
		Status:    domain.Pending,
	})

	return app, nil
}

func (s *ApplicationService) Approve(appID int64) {
	for _, a := range s.appRepo.GetByTopic(0) {
		if a.ID == appID {
			a.Status = domain.Approved
			s.appRepo.Update(a)

			topic, _ := s.topicRepo.GetByID(a.TopicID)
			topic.Status = domain.Taken
			s.topicRepo.Update(topic)
		}
	}
}
