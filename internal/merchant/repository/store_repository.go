package repository

import (
	"high-five-be/internal/merchant/domain/entity"
)

type StoreRepository interface {
	Create(store *entity.Store) error
	FindByID(id uint) (*entity.Store, error)
	FindByMerchantID(merchantID uint) ([]*entity.Store, error)
	CountByMerchantID(merchantID uint) (int64, error)
	Delete(id uint) error
}
