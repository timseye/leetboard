package entities

import "time"

// Session represents a user session
type Session struct {
	ID        string   
	UserName  string    
	AvatarURL string   
	CreatedAt time.Time 
}
