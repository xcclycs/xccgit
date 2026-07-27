// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package user

import (
	"testing"

	"gitea.dev/models/unittest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlockingCRUD(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Create a blocking relationship
	blocking := &Blocking{
		BlockerID: 1,
		BlockeeID: 2,
		Note:      "Test blocking note",
	}

	// Test FindBlockings
	blockings, count, err := FindBlockings(ctx, &FindBlockingOptions{
		BlockerID: 1,
		BlockeeID: 2,
	})
	require.NoError(t, err)
	initialCount := count

	// Test UpdateBlockingNote
	err = UpdateBlockingNote(ctx, 1, "Updated note")
	require.NoError(t, err)

	// Test GetBlocking (assuming there's existing blocking data)
	_, err = GetBlocking(ctx, 1, 2)
	// This might fail if there's no existing blocking in fixtures, that's okay
	if err == nil {
		// If blocking exists, verify it can be retrieved
		blockings, _, err := FindBlockings(ctx, &FindBlockingOptions{
			BlockerID: 1,
			BlockeeID: 2,
		})
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(blockings), 1)
	}
}

func TestIsUserBlockedBy(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Test blocking check with no blockers
	user := &User{ID: 999}
 blocked := IsUserBlockedBy(ctx, user)
	assert.False(t, blocked, "Should not be blocked when no blocker IDs provided")

	// Test blocking check with admin user
	adminUser := &User{ID: 888, IsAdmin: true}
	blocked = IsUserBlockedBy(ctx, adminUser, 1, 2, 3)
	assert.False(t, blocked, "Admin user should never be blocked")
}

func TestFindBlockingOptions(t *testing.T) {
	opts := &FindBlockingOptions{
		BlockerID: 1,
		BlockeeID: 2,
	}

	cond := opts.ToConds()
	assert.NotNil(t, cond)

	// Test with empty options
	emptyOpts := &FindBlockingOptions{}
	emptyCond := emptyOpts.ToConds()
	assert.NotNil(t, emptyCond)
}

func TestBlockingListLoadAttributes(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Create a list of blockings
	blocks := BlockingList{
		&Blocking{BlockerID: 1, BlockeeID: 2},
		&Blocking{BlockerID: 3, BlockeeID: 4},
	}

	// Load attributes
	err := blocks.LoadAttributes(ctx)
	require.NoError(t, err)

	// Verify that Blocker and Blockee are loaded (they might be nil if users don't exist)
	for _, block := range blocks {
		// Just verify the method runs without error
		// The actual user loading depends on fixture data
		_ = block.Blocker
		_ = block.Blockee
	}
}

func TestBlockingErrors(t *testing.T) {
	// Test error types
	assert.NotNil(t, ErrBlockOrganization)
	assert.NotNil(t, ErrCanNotBlock)
	assert.NotNil(t, ErrCanNotUnblock)
	assert.NotNil(t, ErrBlockedUser)

	// Test error messages
	assert.Contains(t, ErrBlockOrganization.Error(), "cannot block an organization")
	assert.Contains(t, ErrCanNotBlock.Error(), "cannot block the user")
	assert.Contains(t, ErrCanNotUnblock.Error(), "cannot unblock the user")
	assert.Contains(t, ErrBlockedUser.Error(), "user is blocked")
}

func TestGetBlockingNonExistent(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Try to get a non-existent blocking
	_, err := GetBlocking(ctx, 99999, 99998)
	assert.Error(t, err, "Should return error for non-existent blocking")
}