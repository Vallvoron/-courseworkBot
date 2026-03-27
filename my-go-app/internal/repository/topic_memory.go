package repository

import "my-go-app/internal/domain"

type topicRepo struct {
	data   []domain.Topic
	nextID int64
}

func NewTopicRepo() TopicRepository {
	return &topicRepo{nextID: 1}
}

func (r *topicRepo) GetAll() []domain.Topic {
	return r.data
}

func (r *topicRepo) GetByID(id int64) (domain.Topic, bool) {
	for _, t := range r.data {
		if t.ID == id {
			return t, true
		}
	}
	return domain.Topic{}, false
}

func (r *topicRepo) Create(t domain.Topic) domain.Topic {
	t.ID = r.nextID
	r.nextID++
	r.data = append(r.data, t)
	return t
}

func (r *topicRepo) Update(t domain.Topic) {
	for i := range r.data {
		if r.data[i].ID == t.ID {
			r.data[i] = t
			return
		}
	}
}
