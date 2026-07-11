package unit_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/berkayvuranok/ticketforge/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndValidateTokenPair(t *testing.T) {
	manager := jwt.NewManager(
		"test-access-secret-min-32-characters-long",
		"test-refresh-secret-min-32-characters-long",
		15*time.Minute,
		168*time.Hour,
	)

	userID := uuid.New()
	tokens, err := manager.GenerateTokenPair(userID, "test@example.com", "user", nil)
	require.NoError(t, err)
	assert.NotEmpty(t, tokens.AccessToken)
	assert.NotEmpty(t, tokens.RefreshToken)

	accessClaims, err := manager.ValidateAccessToken(tokens.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, userID, accessClaims.UserID)
	assert.Equal(t, "test@example.com", accessClaims.Email)
	assert.Equal(t, jwt.AccessToken, accessClaims.TokenType)

	refreshClaims, err := manager.ValidateRefreshToken(tokens.RefreshToken)
	require.NoError(t, err)
	assert.Equal(t, userID, refreshClaims.UserID)
	assert.Equal(t, jwt.RefreshToken, refreshClaims.TokenType)
}

func TestInvalidTokenRejected(t *testing.T) {
	manager := jwt.NewManager(
		"test-access-secret-min-32-characters-long",
		"test-refresh-secret-min-32-characters-long",
		15*time.Minute,
		168*time.Hour,
	)

	_, err := manager.ValidateAccessToken("invalid.token.here")
	assert.Error(t, err)
}
