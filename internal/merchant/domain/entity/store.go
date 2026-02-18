package entity

import "time"

type Store struct {
	ID                 uint
	MerchantID         uint
	GoogleConnectionID uint
	GooglePlaceID      string
	StoreName          string
	Address            string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
