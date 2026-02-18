package valueobject

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPassword_Valid(t *testing.T) {
	pw, err := NewPassword("securepass")
	assert.NoError(t, err)
	assert.Equal(t, "securepass", pw.String())
}

func TestNewPassword_TooShort(t *testing.T) {
	_, err := NewPassword("short")
	assert.Error(t, err)
	assert.Equal(t, "password must be at least 8 characters", err.Error())
}

func TestNewPassword_ExactlyEight(t *testing.T) {
	pw, err := NewPassword("12345678")
	assert.NoError(t, err)
	assert.Equal(t, "12345678", pw.String())
}
