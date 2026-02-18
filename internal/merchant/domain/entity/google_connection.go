package entity

import "time"

type GoogleConnection struct {
	ID              uint
	MerchantID      uint
	GoogleEmail     string
	GoogleAccountID string
	RefreshToken    string
	ConnectedAt     time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
