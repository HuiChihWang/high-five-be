package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBcryptHasher_HashAndCompare(t *testing.T) {
	hasher := NewBcryptHasher()

	hash, err := hasher.Hash("mypassword")
	require.NoError(t, err)
	assert.NotEqual(t, "mypassword", hash)

	err = hasher.Compare(hash, "mypassword")
	assert.NoError(t, err)
}

func TestBcryptHasher_CompareWrong(t *testing.T) {
	hasher := NewBcryptHasher()

	hash, err := hasher.Hash("mypassword")
	require.NoError(t, err)

	err = hasher.Compare(hash, "wrongpassword")
	assert.Error(t, err)
}
