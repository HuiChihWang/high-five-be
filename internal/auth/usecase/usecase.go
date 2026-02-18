package usecase

import (
	"errors"
	"high-five-be/internal/auth/domain/service"
	"high-five-be/internal/auth/domain/valueobject"
	"high-five-be/internal/auth/repository"
	"high-five-be/internal/merchant/domain/entity"
)

type AuthUseCase struct {
	authRepo       repository.AuthRepository
	passwordHasher service.PasswordHasher
	tokenGenerator service.TokenGenerator
}

func NewAuthUseCase(
	authRepo repository.AuthRepository,
	passwordHasher service.PasswordHasher,
	tokenGenerator service.TokenGenerator,
) *AuthUseCase {
	return &AuthUseCase{
		authRepo:       authRepo,
		passwordHasher: passwordHasher,
		tokenGenerator: tokenGenerator,
	}
}

func (u *AuthUseCase) Register(email, password string) (*entity.Merchant, string, error) {
	e, err := valueobject.NewEmail(email)
	if err != nil {
		return nil, "", err
	}

	_, err = valueobject.NewPassword(password)
	if err != nil {
		return nil, "", err
	}

	existing, err := u.authRepo.FindByEmail(e.String())
	if err != nil {
		return nil, "", err
	}
	if existing != nil {
		return nil, "", errors.New("email already registered")
	}

	hash, err := u.passwordHasher.Hash(password)
	if err != nil {
		return nil, "", err
	}

	user := &entity.Merchant{
		Email:        e.String(),
		PasswordHash: hash,
	}

	if err := u.authRepo.Create(user); err != nil {
		return nil, "", err
	}

	token, err := u.tokenGenerator.Generate(user.ID)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (u *AuthUseCase) Login(email, password string) (*entity.Merchant, string, error) {
	user, err := u.authRepo.FindByEmail(email)
	if err != nil {
		return nil, "", err
	}
	if user == nil {
		return nil, "", errors.New("invalid email or password")
	}

	if err := u.passwordHasher.Compare(user.PasswordHash, password); err != nil {
		return nil, "", errors.New("invalid email or password")
	}

	token, err := u.tokenGenerator.Generate(user.ID)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}
