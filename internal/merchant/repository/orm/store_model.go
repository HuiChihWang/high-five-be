package orm

import (
	"high-five-be/internal/merchant/domain/entity"
	"time"
)

type Store struct {
	ID                 uint      `gorm:"primaryKey"`
	MerchantID         uint      `gorm:"index;not null"`
	GoogleConnectionID uint      `gorm:"index;not null"`
	GooglePlaceID      string    `gorm:"type:varchar(255)"`
	StoreName          string    `gorm:"type:varchar(255)"`
	Address            string    `gorm:"type:text"`
	CreatedAt          time.Time `gorm:"autoCreateTime"`
	UpdatedAt          time.Time `gorm:"autoUpdateTime"`

	Merchant         Merchant         `gorm:"foreignKey:MerchantID;constraint:OnDelete:CASCADE"`
	GoogleConnection GoogleConnection `gorm:"foreignKey:GoogleConnectionID;constraint:OnDelete:CASCADE"`
}

func (Store) TableName() string {
	return "stores"
}

func StoreFromEntity(e *entity.Store) *Store {
	return &Store{
		ID:                 e.ID,
		MerchantID:         e.MerchantID,
		GoogleConnectionID: e.GoogleConnectionID,
		GooglePlaceID:      e.GooglePlaceID,
		StoreName:          e.StoreName,
		Address:            e.Address,
		CreatedAt:          e.CreatedAt,
		UpdatedAt:          e.UpdatedAt,
	}
}

func (s *Store) ToEntity() *entity.Store {
	return &entity.Store{
		ID:                 s.ID,
		MerchantID:         s.MerchantID,
		GoogleConnectionID: s.GoogleConnectionID,
		GooglePlaceID:      s.GooglePlaceID,
		StoreName:          s.StoreName,
		Address:            s.Address,
		CreatedAt:          s.CreatedAt,
		UpdatedAt:          s.UpdatedAt,
	}
}
