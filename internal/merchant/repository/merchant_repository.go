package repository

import (
	"high-five-be/internal/merchant/domain/entity"
)

type MerchantRepository interface {
	Create(merchant *entity.Merchant) error
	FindByID(id uint) (*entity.Merchant, error)
	FindByEmail(email string) (*entity.Merchant, error)
	Update(merchant *entity.Merchant) error
}
