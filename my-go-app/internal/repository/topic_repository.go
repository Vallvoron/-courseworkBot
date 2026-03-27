package repository

import "my-go-app/internal/domain"

type TopicRepository interface {
	GetAll() []domain.Topic
	GetByID(id int64) (domain.Topic, bool)
	Create(topic domain.Topic) domain.Topic
	Update(topic domain.Topic)
}
