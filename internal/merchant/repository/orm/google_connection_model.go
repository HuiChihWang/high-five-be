package orm

import (
	"high-five-be/internal/merchant/domain/entity"
	"time"
)

type GoogleConnection struct {
	ID              uint      `gorm:"primaryKey"`
	MerchantID      uint      `gorm:"index;not null"`
	GoogleEmail     string    `gorm:"type:varchar(255)"`
	GoogleAccountID string    `gorm:"type:varchar(255)"`
	RefreshToken    string    `gorm:"type:text"`
	ConnectedAt     time.Time `gorm:"not null"`
	CreatedAt       time.Time `gorm:"autoCreateTime"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime"`

	Merchant Merchant `gorm:"foreignKey:MerchantID;constraint:OnDelete:CASCADE"`
}

func (GoogleConnection) TableName() string {
	return "google_connections"
}

func GoogleConnectionFromEntity(e *entity.GoogleConnection) *GoogleConnection {
	return &GoogleConnection{
		ID:              e.ID,
		MerchantID:      e.MerchantID,
		GoogleEmail:     e.GoogleEmail,
		GoogleAccountID: e.GoogleAccountID,
		RefreshToken:    e.RefreshToken,
		ConnectedAt:     e.ConnectedAt,
		CreatedAt:       e.CreatedAt,
		UpdatedAt:       e.UpdatedAt,
	}
}

func (g *GoogleConnection) ToEntity() *entity.GoogleConnection {
	return &entity.GoogleConnection{
		ID:              g.ID,
		MerchantID:      g.MerchantID,
		GoogleEmail:     g.GoogleEmail,
		GoogleAccountID: g.GoogleAccountID,
		RefreshToken:    g.RefreshToken,
		ConnectedAt:     g.ConnectedAt,
		CreatedAt:       g.CreatedAt,
		UpdatedAt:       g.UpdatedAt,
	}
}
