package usecase

import (
	"errors"
	"high-five-be/internal/merchant/domain/entity"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockUserRepo struct {
	users  map[string]*entity.Merchant
	nextID uint
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:  make(map[string]*entity.Merchant),
		nextID: 1,
	}
}

func (r *mockUserRepo) Create(u *entity.Merchant) error {
	if _, exists := r.users[u.Email]; exists {
		return errors.New("duplicate email")
	}
	u.ID = r.nextID
	r.nextID++
	r.users[u.Email] = u
	return nil
}

func (r *mockUserRepo) FindByID(id uint) (*entity.Merchant, error) {
	for _, u := range r.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, nil
}

func (r *mockUserRepo) FindByEmail(email string) (*entity.Merchant, error) {
	if u, ok := r.users[email]; ok {
		return u, nil
	}
	return nil, nil
}

type mockPasswordHasher struct{}

func (h *mockPasswordHasher) Hash(password string) (string, error) {
	return "hashed:" + password, nil
}

func (h *mockPasswordHasher) Compare(hash, password string) error {
	if hash == "hashed:"+password {
		return nil
	}
	return errors.New("mismatch")
}

type mockTokenGenerator struct{}

func (g *mockTokenGenerator) Generate(userID uint) (string, error) {
	return "token-for-user", nil
}

func (g *mockTokenGenerator) Validate(tokenString string) (uint, error) {
	return 0, nil
}

func TestAuthUseCase_Register_Success(t *testing.T) {
	uc := NewAuthUseCase(newMockUserRepo(), &mockPasswordHasher{}, &mockTokenGenerator{})

	user, token, err := uc.Register("test@example.com", "password123")
	require.NoError(t, err)
	assert.Equal(t, "token-for-user", token)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, uint(1), user.ID)
}

func TestAuthUseCase_Register_DuplicateEmail(t *testing.T) {
	uc := NewAuthUseCase(newMockUserRepo(), &mockPasswordHasher{}, &mockTokenGenerator{})

	_, _, err := uc.Register("test@example.com", "password123")
	require.NoError(t, err)

	_, _, err = uc.Register("test@example.com", "password123")
	assert.Error(t, err)
	assert.Equal(t, "email already registered", err.Error())
}

func TestAuthUseCase_Register_InvalidEmail(t *testing.T) {
	uc := NewAuthUseCase(newMockUserRepo(), &mockPasswordHasher{}, &mockTokenGenerator{})

	_, _, err := uc.Register("not-valid", "password123")
	assert.Error(t, err)
}

func TestAuthUseCase_Register_ShortPassword(t *testing.T) {
	uc := NewAuthUseCase(newMockUserRepo(), &mockPasswordHasher{}, &mockTokenGenerator{})

	_, _, err := uc.Register("test@example.com", "short")
	assert.Error(t, err)
}

func TestAuthUseCase_Login_Success(t *testing.T) {
	uc := NewAuthUseCase(newMockUserRepo(), &mockPasswordHasher{}, &mockTokenGenerator{})

	_, _, err := uc.Register("test@example.com", "password123")
	require.NoError(t, err)

	user, token, err := uc.Login("test@example.com", "password123")
	require.NoError(t, err)
	assert.Equal(t, "token-for-user", token)
	assert.Equal(t, "test@example.com", user.Email)
}

func TestAuthUseCase_Login_WrongPassword(t *testing.T) {
	uc := NewAuthUseCase(newMockUserRepo(), &mockPasswordHasher{}, &mockTokenGenerator{})

	_, _, err := uc.Register("test@example.com", "password123")
	require.NoError(t, err)

	_, _, err = uc.Login("test@example.com", "wrongpassword")
	assert.Error(t, err)
	assert.Equal(t, "invalid email or password", err.Error())
}

func TestAuthUseCase_Login_NonexistentEmail(t *testing.T) {
	uc := NewAuthUseCase(newMockUserRepo(), &mockPasswordHasher{}, &mockTokenGenerator{})

	_, _, err := uc.Login("noone@example.com", "password123")
	assert.Error(t, err)
	assert.Equal(t, "invalid email or password", err.Error())
}
