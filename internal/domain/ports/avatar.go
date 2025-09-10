package ports

import "context"

// Character represents a character with avatar information
type Character struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

// AvatarProvider defines the interface for avatar operations
type AvatarProvider interface {
	GetRandomCharacter(ctx context.Context) (*Character, error)
}
