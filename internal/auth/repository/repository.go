package repository

import (
	"high-five-be/internal/merchant/domain/entity"
)

// AuthRepository defines the interface for authentication-related database operations.
// It uses the canonical Merchant entity as the user model.
type AuthRepository interface {
	Create(user *entity.Merchant) error
	FindByID(id uint) (*entity.Merchant, error)
	FindByEmail(email string) (*entity.Merchant, error)
}
