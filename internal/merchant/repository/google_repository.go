package repository

import (
	"high-five-be/internal/merchant/domain/entity"
)

type GoogleConnectionRepository interface {
	Create(conn *entity.GoogleConnection) error
	FindByID(id uint) (*entity.GoogleConnection, error)
	FindByMerchantID(merchantID uint) ([]*entity.GoogleConnection, error)
	Delete(id uint) error
}
