package domain

type Comment struct {
	ID            int64  `json:"id"`
	ApplicationID int64  `json:"application_id"`
	AuthorID      int64  `json:"author_id"`
	Text          string `json:"text"`
}
