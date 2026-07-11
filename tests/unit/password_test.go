package unit_test

import (
	"testing"

	"github.com/berkayvuranok/ticketforge/pkg/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashAndVerify(t *testing.T) {
	plain := "SecurePassword123!"

	hash, err := password.Hash(plain)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, plain, hash)

	assert.True(t, password.Verify(plain, hash))
	assert.False(t, password.Verify("wrong-password", hash))
}

func TestHashProducesUniqueHashes(t *testing.T) {
	plain := "SecurePassword123!"

	hash1, err := password.Hash(plain)
	require.NoError(t, err)

	hash2, err := password.Hash(plain)
	require.NoError(t, err)

	assert.NotEqual(t, hash1, hash2)
}
