package entity

import "time"

// Merchant is the canonical user model for the application.
type Merchant struct {
	ID              uint
	Email           string
	PasswordHash    string
	Name            string
	ProfileImageURL string
	ContactPhone    string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
