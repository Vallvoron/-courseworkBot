package repository

import "my-go-app/internal/domain"

type ApplicationRepository interface {
	Create(a domain.Application) domain.Application
	GetByID(id int64) (domain.Application, bool)
	GetAll() []domain.Application
	GetByTopic(topicID int64) []domain.Application
	Update(a domain.Application)
}
