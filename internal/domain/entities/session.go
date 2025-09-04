package entities

import "time"

type Session struct {
	ID        string    `json:"id"`
	UserName  string    `json:"user_name"`
	AvatarURL string    `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
}
