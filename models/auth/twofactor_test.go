// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"testing"

	"gitea.dev/models/unittest"
	"gitea.dev/modules/setting"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	setting.SetTestEngine()
}

func TestTwoFactorHashToken(t *testing.T) {
	token := "test-token-12345"
	salt := "test-salt-abc"

	// Test that HashToken produces consistent results
	hash1 := HashToken(token, salt)
	hash2 := HashToken(token, salt)

	assert.Equal(t, hash1, hash2, "Same token and salt should produce same hash")
	assert.NotEmpty(t, hash1, "Hash should not be empty")

	// Test that different tokens produce different hashes
	hash3 := HashToken("different-token", salt)
	assert.NotEqual(t, hash1, hash3, "Different tokens should produce different hashes")

	// Test that different salts produce different hashes
	hash4 := HashToken(token, "different-salt")
	assert.NotEqual(t, hash1, hash4, "Different salts should produce different hashes")
}

func TestTwoFactorGenerateAndVerifyScratchToken(t *testing.T) {
	tf := &TwoFactor{
		UID:    1,
		Secret: "test-secret",
	}

	// Generate a scratch token
	token, err := tf.GenerateScratchToken()
	require.NoError(t, err)
	assert.NotEmpty(t, token, "Scratch token should not be empty")
	assert.NotEmpty(t, tf.ScratchSalt, "Scratch salt should be set")
	assert.NotEmpty(t, tf.ScratchHash, "Scratch hash should be set")

	// Verify the scratch token
	valid := tf.VerifyScratchToken(token)
	assert.True(t, valid, "Generated scratch token should be valid")

	// Verify wrong token
	valid = tf.VerifyScratchToken("wrong-token")
	assert.False(t, valid, "Wrong scratch token should be invalid")

	// Verify empty token
	valid = tf.VerifyScratchToken("")
	assert.False(t, valid, "Empty token should be invalid")
}

func TestTwoFactorSecretEncryption(t *testing.T) {
	tf := &TwoFactor{}

	secret := "my-secret-key-123"
	err := tf.SetSecret(secret)
	require.NoError(t, err)
	assert.NotEmpty(t, tf.Secret, "Secret should be set and encrypted")

	// The stored secret should be encrypted (base64 encoded)
	assert.NotEqual(t, secret, tf.Secret, "Secret should be encrypted, not stored in plaintext")
}

func TestTwoFactorCRUD(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Create a new two-factor authentication
	tf := &TwoFactor{
		UID:    100,
		Secret: "test-secret",
	}
	err := tf.GenerateScratchToken()
	require.NoError(t, err)

	err = NewTwoFactor(ctx, tf)
	require.NoError(t, err)
	assert.Greater(t, tf.ID, int64(0), "TwoFactor ID should be set after insert")

	// Get two-factor by UID
	retrieved, err := GetTwoFactorByUID(ctx, 100)
	require.NoError(t, err)
	assert.Equal(t, tf.ID, retrieved.ID)
	assert.Equal(t, int64(100), retrieved.UID)

	// Check if two-factor exists for UID
	has, err := HasTwoFactorByUID(ctx, 100)
	require.NoError(t, err)
	assert.True(t, has, "Should have two-factor for UID")

	// Update two-factor
	retrieved.ScratchSalt = "updated-salt"
	err = UpdateTwoFactor(ctx, retrieved)
	require.NoError(t, err)

	// Verify update
	updated, err := GetTwoFactorByUID(ctx, 100)
	require.NoError(t, err)
	assert.Equal(t, "updated-salt", updated.ScratchSalt)

	// Delete two-factor
	err = DeleteTwoFactorByID(ctx, tf.ID, 100)
	require.NoError(t, err)

	// Verify deletion
	_, err = GetTwoFactorByUID(ctx, 100)
	assert.True(t, IsErrTwoFactorNotEnrolled(err), "Should return ErrTwoFactorNotEnrolled after deletion")
}

func TestTwoFactorNonExistent(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Try to get non-existent two-factor
	_, err := GetTwoFactorByUID(ctx, 99999)
	assert.True(t, IsErrTwoFactorNotEnrolled(err), "Should return ErrTwoFactorNotEnrolled for non-existent UID")

	// Check non-existent UID
	has, err := HasTwoFactorByUID(ctx, 99999)
	require.NoError(t, err)
	assert.False(t, has, "Should not have two-factor for non-existent UID")
}

func TestDeleteTwoFactorByIDWrongUser(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Create a two-factor for user 200
	tf := &TwoFactor{
		UID:    200,
		Secret: "test-secret",
	}
	err := tf.GenerateScratchToken()
	require.NoError(t, err)
	err = NewTwoFactor(ctx, tf)
	require.NoError(t, err)

	// Try to delete with wrong user ID
	err = DeleteTwoFactorByID(ctx, tf.ID, 999)
	assert.True(t, IsErrTwoFactorNotEnrolled(err), "Should return error when deleting with wrong user ID")

	// Cleanup
	_ = DeleteTwoFactorByID(ctx, tf.ID, 200)
}

func TestHasTwoFactorOrWebAuthn(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Test when user has two-factor
	tf := &TwoFactor{
		UID:    300,
		Secret: "test-secret",
	}
	err := tf.GenerateScratchToken()
	require.NoError(t, err)
	err = NewTwoFactor(ctx, tf)
	require.NoError(t, err)

	has, err := HasTwoFactorOrWebAuthn(ctx, 300)
	require.NoError(t, err)
	assert.True(t, has, "Should have two-factor or webauthn")

	// Test when user has neither
	has, err = HasTwoFactorOrWebAuthn(ctx, 99999)
	require.NoError(t, err)
	assert.False(t, has, "Should not have two-factor or webauthn for non-existent user")

	// Cleanup
	_ = DeleteTwoFactorByID(ctx, tf.ID, 300)
}