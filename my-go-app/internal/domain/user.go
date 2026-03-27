package domain

type Role string

const (
	StudentRole Role = "student"
	TeacherRole Role = "teacher"
)

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role Role   `json:"role"`
}
