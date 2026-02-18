package repository

import (
	"errors"
	"high-five-be/internal/merchant/domain/entity"
	"high-five-be/internal/merchant/repository/orm"

	"gorm.io/gorm"
)

type StoreRepoImpl struct {
	db *gorm.DB
}

func NewStoreRepoImpl(db *gorm.DB) *StoreRepoImpl {
	return &StoreRepoImpl{db: db}
}

func (r *StoreRepoImpl) Create(store *entity.Store) error {
	m := orm.StoreFromEntity(store)
	if err := r.db.Create(m).Error; err != nil {
		return err
	}
	store.ID = m.ID
	store.CreatedAt = m.CreatedAt
	store.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *StoreRepoImpl) FindByID(id uint) (*entity.Store, error) {
	var m orm.Store
	if err := r.db.First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *StoreRepoImpl) FindByMerchantID(merchantID uint) ([]*entity.Store, error) {
	var models []orm.Store
	if err := r.db.Where("merchant_id = ?", merchantID).Find(&models).Error; err != nil {
		return nil, err
	}

	entities := make([]*entity.Store, 0, len(models))
	for i := range models {
		entities = append(entities, models[i].ToEntity())
	}
	return entities, nil
}

func (r *StoreRepoImpl) CountByMerchantID(merchantID uint) (int64, error) {
	var count int64
	err := r.db.Model(&orm.Store{}).Where("merchant_id = ?", merchantID).Count(&count).Error
	return count, err
}

func (r *StoreRepoImpl) Delete(id uint) error {
	return r.db.Delete(&orm.Store{}, id).Error
}
