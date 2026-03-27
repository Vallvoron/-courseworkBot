package repository

import "my-go-app/internal/domain"

type appRepo struct {
	data   []domain.Application
	nextID int64
}

func NewApplicationRepo() ApplicationRepository {
	return &appRepo{nextID: 1}
}

func (r *appRepo) Create(a domain.Application) domain.Application {
	a.ID = r.nextID
	r.nextID++
	r.data = append(r.data, a)
	return a
}

func (r *appRepo) GetByID(id int64) (domain.Application, bool) {
	for _, a := range r.data {
		if a.ID == id {
			return a, true
		}
	}
	return domain.Application{}, false
}

func (r *appRepo) GetAll() []domain.Application {
	return r.data
}

func (r *appRepo) GetByTopic(topicID int64) []domain.Application {
	var res []domain.Application
	for _, a := range r.data {
		if a.TopicID == topicID {
			res = append(res, a)
		}
	}
	return res
}

func (r *appRepo) Update(a domain.Application) {
	for i := range r.data {
		if r.data[i].ID == a.ID {
			r.data[i] = a
			return
		}
	}
}
