package valueobject

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewEmail_Valid(t *testing.T) {
	email, err := NewEmail("Test@Example.COM")
	assert.NoError(t, err)
	assert.Equal(t, "test@example.com", email.String())
}

func TestNewEmail_Empty(t *testing.T) {
	_, err := NewEmail("")
	assert.Error(t, err)
	assert.Equal(t, "email cannot be empty", err.Error())
}

func TestNewEmail_Invalid(t *testing.T) {
	_, err := NewEmail("not-an-email")
	assert.Error(t, err)
	assert.Equal(t, "invalid email format", err.Error())
}

func TestNewEmail_Trimmed(t *testing.T) {
	email, err := NewEmail("  user@test.com  ")
	assert.NoError(t, err)
	assert.Equal(t, "user@test.com", email.String())
}
