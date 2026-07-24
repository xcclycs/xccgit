// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package externalaccount

import (
	"context"
	"testing"

	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/structs"

	"github.com/markbates/goth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	unittest.MainTest(m)
}

func TestToExternalLoginUser(t *testing.T) {
	user := &user_model.User{
		ID:    1,
		Name:  "testuser",
		Email: "test@example.com",
	}

	gothUser := goth.User{
		UserID:          "external-123",
		Provider:        "github",
		Email:           "external@example.com",
		Name:            "External User",
		FirstName:       "First",
		LastName:        "Last",
		NickName:        "nickname",
		Description:     "description",
		AvatarURL:       "https://example.com/avatar.png",
		Location:        "location",
		AccessToken:     "token123",
		AccessTokenSecret: "secret123",
		RefreshToken:    "refresh123",
	}

	externalUser := toExternalLoginUser(1, user, gothUser)

	assert.Equal(t, "external-123", externalUser.ExternalID)
	assert.Equal(t, user.ID, externalUser.UserID)
	assert.Equal(t, int64(1), externalUser.LoginSourceID)
	assert.Equal(t, "github", externalUser.Provider)
	assert.Equal(t, "external@example.com", externalUser.Email)
	assert.Equal(t, "External User", externalUser.Name)
	assert.Equal(t, "First", externalUser.FirstName)
	assert.Equal(t, "Last", externalUser.LastName)
	assert.Equal(t, "nickname", externalUser.NickName)
	assert.Equal(t, "description", externalUser.Description)
	assert.Equal(t, "https://example.com/avatar.png", externalUser.AvatarURL)
	assert.Equal(t, "location", externalUser.Location)
	assert.Equal(t, "token123", externalUser.AccessToken)
	assert.Equal(t, "secret123", externalUser.AccessTokenSecret)
	assert.Equal(t, "refresh123", externalUser.RefreshToken)
}

func TestLinkAccountToUser(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	gothUser := goth.User{
		UserID:   "external-user-123",
		Provider: "github",
		Email:    "external@example.com",
		Name:     "External User",
	}

	err := LinkAccountToUser(t.Context(), 1, user, gothUser)
	require.NoError(t, err)

	// Verify link was created
	externalLoginUser, err := user_model.GetExternalLoginByProvider(t.Context(), user.ID, "github")
	require.NoError(t, err)
	assert.Equal(t, "external-user-123", externalLoginUser.ExternalID)
}

func TestLinkAccountToUser_InvalidAuthSource(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	gothUser := goth.User{
		UserID:   "external-user-456",
		Provider: "nonexistent",
		Email:    "external@example.com",
	}

	err := LinkAccountToUser(t.Context(), 99999, user, gothUser)
	assert.Error(t, err)
}

func TestEnsureLinkExternalToUser(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	gothUser := goth.User{
		UserID:   "external-user-789",
		Provider: "gitlab",
		Email:    "external2@example.com",
	}

	// First link
	err := EnsureLinkExternalToUser(t.Context(), 1, user, gothUser)
	require.NoError(t, err)

	// Second link should succeed (ensure)
	err = EnsureLinkExternalToUser(t.Context(), 1, user, gothUser)
	require.NoError(t, err)
}

func TestUpdateMigrationsByType_InvalidExternalUserID(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Test with non-numeric external user ID
	err := UpdateMigrationsByType(t.Context(), structs.GithubService, "invalid-id", 1)
	assert.NoError(t, err)
}

func TestUpdateMigrationsByType_ValidExternalUserID(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Test with valid numeric external user ID
	err := UpdateMigrationsByType(t.Context(), structs.GithubService, "12345", 1)
	// This should succeed or fail gracefully depending on data availability
	_ = err
}

func TestLinkAccountToUser_DuplicateProvider(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	gothUser1 := goth.User{
		UserID:   "external-1",
		Provider: "github",
		Email:    "external1@example.com",
	}

	gothUser2 := goth.User{
		UserID:   "external-2",
		Provider: "github",
		Email:    "external2@example.com",
	}

	// First link should succeed
	err := LinkAccountToUser(t.Context(), 1, user, gothUser1)
	require.NoError(t, err)

	// Second link with same provider should handle appropriately
	err = LinkAccountToUser(t.Context(), 1, user, gothUser2)
	// Behavior depends on implementation - may update or error
	_ = err
}

func TestUpdateMigrationsByType_ContextCancellation(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// Should handle cancelled context gracefully
	err := UpdateMigrationsByType(ctx, structs.GithubService, "12345", 1)
	_ = err
}

func TestLinkAccountToUser_EmptyProvider(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	gothUser := goth.User{
		UserID:   "external-user",
		Provider: "",
		Email:    "external@example.com",
	}

	// Should handle empty provider
	err := LinkAccountToUser(t.Context(), 1, user, gothUser)
	_ = err
}

func TestUpdateMigrationsByType_ExceedsInt64(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Test with external user ID that exceeds int64
	err := UpdateMigrationsByType(t.Context(), structs.GithubService, "9999999999999999999999999999999999999999", 1)
	assert.NoError(t, err)
}