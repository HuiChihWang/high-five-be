package usecase

import (
	"errors"
	"high-five-be/internal/merchant/domain/entity"
	"high-five-be/internal/merchant/repository"
)

type ProfileUseCase struct {
	merchantRepo repository.MerchantRepository
}

func NewProfileUseCase(merchantRepo repository.MerchantRepository) *ProfileUseCase {
	return &ProfileUseCase{merchantRepo: merchantRepo}
}

func (uc *ProfileUseCase) GetProfile(merchantID uint) (*entity.Merchant, error) {
	merchant, err := uc.merchantRepo.FindByID(merchantID)
	if err != nil {
		return nil, err
	}
	if merchant == nil {
		return nil, errors.New("merchant not found")
	}

	return merchant, nil
}

type UpdateProfileParams struct {
	Name            string
	ProfileImageURL string
	ContactPhone    string
}

func (uc *ProfileUseCase) UpdateProfile(merchantID uint, params UpdateProfileParams) (*entity.Merchant, error) {
	merchant, err := uc.merchantRepo.FindByID(merchantID)
	if err != nil {
		return nil, err
	}
	if merchant == nil {
		return nil, errors.New("merchant not found")
	}

	if params.Name != "" {
		merchant.Name = params.Name
	}
	if params.ContactPhone != "" {
		merchant.ContactPhone = params.ContactPhone
	}
	if params.ProfileImageURL != "" {
		merchant.ProfileImageURL = params.ProfileImageURL
	}

	if err := uc.merchantRepo.Update(merchant); err != nil {
		return nil, err
	}

	return merchant, nil
}
