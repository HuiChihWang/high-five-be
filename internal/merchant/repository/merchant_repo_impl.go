package repository

import (
	"errors"
	"high-five-be/internal/merchant/domain/entity"
	"high-five-be/internal/merchant/repository/orm"

	"gorm.io/gorm"
)

type MerchantRepoImpl struct {
	db *gorm.DB
}

func NewMerchantRepoImpl(db *gorm.DB) *MerchantRepoImpl {
	return &MerchantRepoImpl{db: db}
}

func (r *MerchantRepoImpl) Create(merchant *entity.Merchant) error {
	m := orm.MerchantFromEntity(merchant)
	if err := r.db.Create(m).Error; err != nil {
		return err
	}
	merchant.ID = m.ID
	merchant.CreatedAt = m.CreatedAt
	merchant.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *MerchantRepoImpl) FindByID(id uint) (*entity.Merchant, error) {
	var m orm.Merchant
	if err := r.db.First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *MerchantRepoImpl) FindByEmail(email string) (*entity.Merchant, error) {
	var m orm.Merchant
	if err := r.db.Where("email = ?", email).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *MerchantRepoImpl) Update(merchant *entity.Merchant) error {
	m := orm.MerchantFromEntity(merchant)
	return r.db.Save(m).Error
}
