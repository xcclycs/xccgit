// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"testing"

	"gitea.dev/models/unittest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionCRUD(t *testing.T) {
	ctx, t := unittest.Context(t), t

	sessionKey := "test-session-key"
	sessionData := []byte("test-session-data")

	// Test UpdateSession (insert new)
	err := UpdateSession(ctx, sessionKey, sessionData)
	require.NoError(t, err)

	// Test ReadSession
	session, err := ReadSession(ctx, sessionKey)
	require.NoError(t, err)
	assert.Equal(t, sessionKey, session.Key)
	assert.Equal(t, sessionData, session.Data)

	// Test UpdateSession (update existing)
	updatedData := []byte("updated-session-data")
	err = UpdateSession(ctx, sessionKey, updatedData)
	require.NoError(t, err)

	updated, err := ReadSession(ctx, sessionKey)
	require.NoError(t, err)
	assert.Equal(t, updatedData, updated.Data)

	// Test ExistSession
	exists, err := ExistSession(ctx, sessionKey)
	require.NoError(t, err)
	assert.True(t, exists, "Session should exist")

	// Test non-existent session
	exists, err = ExistSession(ctx, "non-existent-key")
	require.NoError(t, err)
	assert.False(t, exists, "Non-existent session should not exist")

	// Test DestroySession
	err = DestroySession(ctx, sessionKey)
	require.NoError(t, err)

	// Verify deletion
	exists, err = ExistSession(ctx, sessionKey)
	require.NoError(t, err)
	assert.False(t, exists, "Session should be deleted")
}

func TestReadSessionCreateIfNotExist(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Read non-existent session should create it
	newKey := "new-session-key"
	session, err := ReadSession(ctx, newKey)
	require.NoError(t, err)
	assert.Equal(t, newKey, session.Key)

	// Verify it was created
	exists, err := ExistSession(ctx, newKey)
	require.NoError(t, err)
	assert.True(t, exists)

	// Cleanup
	_ = DestroySession(ctx, newKey)
}

func TestRegenerateSession(t *testing.T) {
	ctx, t := unittest.Context(t), t

	oldKey := "old-session-key"
	newKey := "new-session-key"
	sessionData := []byte("test-data")

	// Create initial session
	err := UpdateSession(ctx, oldKey, sessionData)
	require.NoError(t, err)

	// Regenerate session
	session, err := RegenerateSession(ctx, oldKey, newKey)
	require.NoError(t, err)
	assert.Equal(t, newKey, session.Key)

	// Verify old session no longer exists with old key
	exists, err := ExistSession(ctx, oldKey)
	require.NoError(t, err)
	assert.False(t, exists, "Old session key should not exist")

	// Verify new session exists
	newSession, err := ReadSession(ctx, newKey)
	require.NoError(t, err)
	assert.Equal(t, newKey, newSession.Key)

	// Cleanup
	_ = DestroySession(ctx, newKey)
}

func TestRegenerateSessionOldNotExist(t *testing.T) {
	ctx, t := unittest.Context(t), t

	oldKey := "non-existent-old"
	newKey := "brand-new-key"

	// Regenerate from non-existent old key should create new
	session, err := RegenerateSession(ctx, oldKey, newKey)
	require.NoError(t, err)
	assert.Equal(t, newKey, session.Key)

	// Verify new session was created
	exists, err := ExistSession(ctx, newKey)
	require.NoError(t, err)
	assert.True(t, exists)

	// Cleanup
	_ = DestroySession(ctx, newKey)
}

func TestRegenerateSessionNewKeyAlreadyExists(t *testing.T) {
	ctx, t := unittest.Context(t), t

	oldKey := "old-key-conflict"
	newKey := "new-key-conflict"

	// Create both sessions
	err := UpdateSession(ctx, oldKey, []byte("old-data"))
	require.NoError(t, err)
	err = UpdateSession(ctx, newKey, []byte("new-data"))
	require.NoError(t, err)

	// Try to regenerate to existing key
	_, err = RegenerateSession(ctx, oldKey, newKey)
	assert.Error(t, err, "Should return error when new key already exists")

	// Cleanup
	_ = DestroySession(ctx, oldKey)
	_ = DestroySession(ctx, newKey)
}

func TestCountSessions(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Get initial count
	initialCount, err := CountSessions(ctx)
	require.NoError(t, err)

	// Add a few sessions
	for i := 0; i < 3; i++ {
		key := "count-test-" + string(rune('a'+i))
		err := UpdateSession(ctx, key, []byte("data"))
		require.NoError(t, err)
	}

	// Count should have increased
	newCount, err := CountSessions(ctx)
	require.NoError(t, err)
	assert.Equal(t, initialCount+3, newCount)

	// Cleanup
	for i := 0; i < 3; i++ {
		key := "count-test-" + string(rune('a'+i))
		_ = DestroySession(ctx, key)
	}
}

func TestCleanupSessions(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Create sessions
	oldKey := "old-session"
	newKey := "new-session"

	err := UpdateSession(ctx, oldKey, []byte("old"))
	require.NoError(t, err)
	err = UpdateSession(ctx, newKey, []byte("new"))
	require.NoError(t, err)

	// Cleanup with max lifetime (this won't delete our test sessions since they're recent)
	err = CleanupSessions(ctx, 3600) // 1 hour
	require.NoError(t, err)

	// Both sessions should still exist
	exists, err := ExistSession(ctx, oldKey)
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = ExistSession(ctx, newKey)
	require.NoError(t, err)
	assert.True(t, exists)

	// Cleanup
	_ = DestroySession(ctx, oldKey)
	_ = DestroySession(ctx, newKey)
}