package orm

import (
	"high-five-be/internal/merchant/domain/entity"
	"time"
)

type Merchant struct {
	ID              uint      `gorm:"primaryKey"`
	Email           string    `gorm:"type:varchar(255);uniqueIndex;not null"`
	PasswordHash    string    `gorm:"type:varchar(255);not null"`
	Name            string    `gorm:"type:varchar(255)"`
	ProfileImageURL string    `gorm:"type:text"`
	ContactPhone    string    `gorm:"type:varchar(50)"`
	CreatedAt       time.Time `gorm:"autoCreateTime"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime"`
}

func (Merchant) TableName() string {
	return "merchants"
}

func MerchantFromEntity(e *entity.Merchant) *Merchant {
	return &Merchant{
		ID:              e.ID,
		Email:           e.Email,
		PasswordHash:    e.PasswordHash,
		Name:            e.Name,
		ProfileImageURL: e.ProfileImageURL,
		ContactPhone:    e.ContactPhone,
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}

func (m *Merchant) ToEntity() *entity.Merchant {
	return &entity.Merchant{
		ID:              m.ID,
		Email:           m.Email,
		PasswordHash:    m.PasswordHash,
		Name:            m.Name,
		ProfileImageURL: m.ProfileImageURL,
		ContactPhone:    m.ContactPhone,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}
