package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTGenerator_GenerateAndValidate(t *testing.T) {
	gen := NewJWTGenerator("test-secret", "72")

	token, err := gen.Generate(42)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	userID, err := gen.Validate(token)
	require.NoError(t, err)
	assert.Equal(t, uint(42), userID)
}

func TestJWTGenerator_InvalidToken(t *testing.T) {
	gen := NewJWTGenerator("test-secret", "72")

	_, err := gen.Validate("invalid-token")
	assert.Error(t, err)
}

func TestJWTGenerator_WrongSecret(t *testing.T) {
	gen1 := NewJWTGenerator("secret-1", "72")
	gen2 := NewJWTGenerator("secret-2", "72")

	token, err := gen1.Generate(1)
	require.NoError(t, err)

	_, err = gen2.Validate(token)
	assert.Error(t, err)
}
