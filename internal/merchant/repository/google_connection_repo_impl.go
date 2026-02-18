package repository

import (
	"errors"
	"high-five-be/internal/auth/domain/service"
	"high-five-be/internal/merchant/domain/entity"
	"high-five-be/internal/merchant/repository/orm"

	"gorm.io/gorm"
)

type GoogleConnectionRepoImpl struct {
	db     *gorm.DB
	cipher *service.AESCipher
}

func NewGoogleConnectionRepoImpl(db *gorm.DB, cipher *service.AESCipher) *GoogleConnectionRepoImpl {
	return &GoogleConnectionRepoImpl{db: db, cipher: cipher}
}

func (r *GoogleConnectionRepoImpl) Create(conn *entity.GoogleConnection) error {
	m := orm.GoogleConnectionFromEntity(conn)

	encrypted, err := r.cipher.Encrypt(m.RefreshToken)
	if err != nil {
		return err
	}
	m.RefreshToken = encrypted

	if err := r.db.Create(m).Error; err != nil {
		return err
	}
	conn.ID = m.ID
	conn.CreatedAt = m.CreatedAt
	conn.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *GoogleConnectionRepoImpl) FindByID(id uint) (*entity.GoogleConnection, error) {
	var m orm.GoogleConnection
	if err := r.db.First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return r.toEntityDecrypted(&m)
}

func (r *GoogleConnectionRepoImpl) FindByMerchantID(merchantID uint) ([]*entity.GoogleConnection, error) {
	var models []orm.GoogleConnection
	if err := r.db.Where("merchant_id = ?", merchantID).Find(&models).Error; err != nil {
		return nil, err
	}

	entities := make([]*entity.GoogleConnection, 0, len(models))
	for i := range models {
		e, err := r.toEntityDecrypted(&models[i])
		if err != nil {
			return nil, err
		}
		entities = append(entities, e)
	}
	return entities, nil
}

func (r *GoogleConnectionRepoImpl) Delete(id uint) error {
	return r.db.Delete(&orm.GoogleConnection{}, id).Error
}

func (r *GoogleConnectionRepoImpl) toEntityDecrypted(m *orm.GoogleConnection) (*entity.GoogleConnection, error) {
	e := m.ToEntity()
	if m.RefreshToken != "" {
		decrypted, err := r.cipher.Decrypt(m.RefreshToken)
		if err != nil {
			return nil, err
		}
		e.RefreshToken = decrypted
	}
	return e, nil
}
