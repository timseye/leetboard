package entities

import "time"

// Post represents a post in the imageboard
type Post struct {
	ID        int       
	Title     string     
	Content   string     
	ImageURL  string     
	CreatedAt time.Time  
	DeletedAt *time.Time 
}
