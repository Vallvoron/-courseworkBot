package domain

type TopicStatus string

const (
	Available TopicStatus = "available"
	Taken     TopicStatus = "taken"
)

type Topic struct {
	ID          int64       `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	TeacherID   int64       `json:"teacher_id"`
	Status      TopicStatus `json:"status"`
}
