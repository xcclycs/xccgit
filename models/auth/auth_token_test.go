// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"testing"

	"gitea.dev/models/unittest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	unittest.MainTest(m)
}

func TestAuthTokenCRUD(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Test InsertAuthToken
	token := &AuthToken{
		ID:          "test-token-id",
		TokenHash:   "test-hash",
		UserID:      1,
		ExpiresUnix: 0,
	}

	err := InsertAuthToken(ctx, token)
	require.NoError(t, err)

	// Test GetAuthTokenByID
	retrieved, err := GetAuthTokenByID(ctx, "test-token-id")
	require.NoError(t, err)
	assert.Equal(t, "test-token-id", retrieved.ID)
	assert.Equal(t, "test-hash", retrieved.TokenHash)
	assert.Equal(t, int64(1), retrieved.UserID)

	// Test UpdateAuthTokenByID
	retrieved.TokenHash = "updated-hash"
	err = UpdateAuthTokenByID(ctx, retrieved)
	require.NoError(t, err)

	updated, err := GetAuthTokenByID(ctx, "test-token-id")
	require.NoError(t, err)
	assert.Equal(t, "updated-hash", updated.TokenHash)

	// Test DeleteAuthTokenByID
	err = DeleteAuthTokenByID(ctx, "test-token-id")
	require.NoError(t, err)

	// Verify deletion
	_, err = GetAuthTokenByID(ctx, "test-token-id")
	assert.Equal(t, ErrAuthTokenNotExist, err)
}

func TestDeleteAuthTokensByUserID(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Insert multiple tokens for the same user
	token1 := &AuthToken{
		ID:          "user-token-1",
		TokenHash:   "hash1",
		UserID:      2,
		ExpiresUnix: 0,
	}
	token2 := &AuthToken{
		ID:          "user-token-2",
		TokenHash:   "hash2",
		UserID:      2,
		ExpiresUnix: 0,
	}

	err := InsertAuthToken(ctx, token1)
	require.NoError(t, err)
	err = InsertAuthToken(ctx, token2)
	require.NoError(t, err)

	// Delete all tokens for user
	err = DeleteAuthTokensByUserID(ctx, 2)
	require.NoError(t, err)

	// Verify both tokens are deleted
	_, err = GetAuthTokenByID(ctx, "user-token-1")
	assert.Equal(t, ErrAuthTokenNotExist, err)
	_, err = GetAuthTokenByID(ctx, "user-token-2")
	assert.Equal(t, ErrAuthTokenNotExist, err)
}

func TestDeleteExpiredAuthTokens(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Insert an expired token (negative ExpiresUnix means it's expired)
	expiredToken := &AuthToken{
		ID:          "expired-token",
		TokenHash:   "expired-hash",
		UserID:      3,
		ExpiresUnix: -1000, // Already expired
	}
	validToken := &AuthToken{
		ID:          "valid-token",
		TokenHash:   "valid-hash",
		UserID:      3,
		ExpiresUnix: 999999999, // Far future
	}

	err := InsertAuthToken(ctx, expiredToken)
	require.NoError(t, err)
	err = InsertAuthToken(ctx, validToken)
	require.NoError(t, err)

	// Delete expired tokens
	err = DeleteExpiredAuthTokens(ctx)
	require.NoError(t, err)

	// Verify expired token is deleted
	_, err = GetAuthTokenByID(ctx, "expired-token")
	assert.Equal(t, ErrAuthTokenNotExist, err)

	// Verify valid token still exists
	_, err = GetAuthTokenByID(ctx, "valid-token")
	require.NoError(t, err)

	// Cleanup
	_ = DeleteAuthTokenByID(ctx, "valid-token")
}

func TestGetAuthTokenByIDNonExistent(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Try to get a non-existent token
	_, err := GetAuthTokenByID(ctx, "non-existent-token")
	assert.Equal(t, ErrAuthTokenNotExist, err)
}