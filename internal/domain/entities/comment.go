package entities

import "time"

type Comment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	Content   string    `json:"content"`
	ImageLink string    `json:"image_link"`
	CreatedAt time.Time `json:"created_at"`
}
