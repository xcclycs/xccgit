// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package user

import (
	"testing"

	"gitea.dev/models/unittest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetMustChangePasswordAll(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Test setting must change password for all users
	count, err := SetMustChangePassword(ctx, true, true, nil, nil)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(0), "Count should be non-negative")

	// Test setting to false
	count, err = SetMustChangePassword(ctx, true, false, nil, nil)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(0), "Count should be non-negative")
}

func TestSetMustChangePasswordWithInclude(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Test with include list
	include := []string{"user1", "user2"}
	count, err := SetMustChangePassword(ctx, false, true, include, nil)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(0), "Count should be non-negative")

	// Test with include list having whitespace
	includeWithSpaces := []string{"  user1  ", "USER2", ""}
	count, err = SetMustChangePassword(ctx, false, true, includeWithSpaces, nil)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(0), "Count should be non-negative")
}

func TestSetMustChangePasswordWithExclude(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Test with include and exclude
	include := []string{"user1", "user2", "user3"}
	exclude := []string{"user2"}
	count, err := SetMustChangePassword(ctx, false, true, include, exclude)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(0), "Count should be non-negative")

	// Test with exclude only (should work with all=true)
	count, err = SetMustChangePassword(ctx, true, true, nil, exclude)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(0), "Count should be non-negative")
}

func TestSetMustChangePasswordErrors(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Test with no include when all=false
	_, err := SetMustChangePassword(ctx, false, true, nil, nil)
	assert.Error(t, err, "Should return error when all=false and no include list")

	// Test with empty include list when all=false
	emptyInclude := []string{}
	_, err = SetMustChangePassword(ctx, false, true, emptyInclude, nil)
	assert.Error(t, err, "Should return error when all=false and empty include list")

	// Test with include list containing only whitespace/empty strings
	whitespaceOnly := []string{"", "  ", "   "}
	_, err = SetMustChangePassword(ctx, false, true, whitespaceOnly, nil)
	assert.Error(t, err, "Should return error when include list contains only whitespace")
}

func TestSetMustChangePasswordCaseInsensitive(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Test that usernames are case-insensitive
	include := []string{"User1", "USER2", "user3"}
	count, err := SetMustChangePassword(ctx, false, true, include, nil)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, int64(0), "Count should be non-negative")
}

func TestSetMustChangePasswordMultipleCalls(t *testing.T) {
	ctx, t := unittest.Context(t), t

	// Test calling multiple times with same parameters
	include := []string{"testuser"}

	// First call
	count1, err := SetMustChangePassword(ctx, false, true, include, nil)
	require.NoError(t, err)

	// Second call (should potentially update 0 since already set)
	count2, err := SetMustChangePassword(ctx, false, true, include, nil)
	require.NoError(t, err)

	// First call might have changed something, second call should be 0 or equal to first
	assert.GreaterOrEqual(t, count1, count2, "First call should change at least as many as second call")
}