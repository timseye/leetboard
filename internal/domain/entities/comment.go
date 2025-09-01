package entities

import "time"

// Comment represents a comment on a post
type Comment struct {
	ID        int     
	PostID    int       
	Content   string   
	ImageURL  string   
	CreatedAt time.Time 
}
