package domain

type ApplicationStatus string

const (
	Pending  ApplicationStatus = "pending"
	Approved ApplicationStatus = "approved"
	Rejected ApplicationStatus = "rejected"
)

type Application struct {
	ID        int64             `json:"id"`
	StudentID int64             `json:"student_id"`
	TopicID   int64             `json:"topic_id"`
	Status    ApplicationStatus `json:"status"`
}
