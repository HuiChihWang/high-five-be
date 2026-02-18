package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAESCipher_EncryptDecrypt(t *testing.T) {
	cipher, err := NewAESCipher("01234567890123456789012345678901")
	require.NoError(t, err)

	plaintext := "my-secret-refresh-token"

	encrypted, err := cipher.Encrypt(plaintext)
	require.NoError(t, err)
	assert.NotEqual(t, plaintext, encrypted)

	decrypted, err := cipher.Decrypt(encrypted)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)
}

func TestAESCipher_InvalidKeyLength(t *testing.T) {
	_, err := NewAESCipher("too-short")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "32 bytes")
}

func TestAESCipher_DecryptInvalid(t *testing.T) {
	cipher, err := NewAESCipher("01234567890123456789012345678901")
	require.NoError(t, err)

	_, err = cipher.Decrypt("not-valid-base64!!!")
	assert.Error(t, err)
}
