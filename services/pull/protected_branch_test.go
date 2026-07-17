// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pull

import (
	"testing"

	git_model "gitea.dev/models/git"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateOrUpdateProtectedBranch(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})

	t.Run("CreateNewProtectedBranch", func(t *testing.T) {
		protectedBranch := &git_model.ProtectedBranch{
			RepoID:   repo.ID,
			RuleName: "feature/test",
			Priority: 1,
			CanPush:  false,
		}

		err := CreateOrUpdateProtectedBranch(ctx, repo, protectedBranch, git_model.WhitelistOptions{})
		require.NoError(t, err)

		found, err := git_model.GetProtectedBranchRuleByName(ctx, repo.ID, "feature/test")
		require.NoError(t, err)
		require.NotNil(t, found)
		assert.Equal(t, "feature/test", found.RuleName)
	})

	t.Run("CreatePlainBranchRule", func(t *testing.T) {
		protectedBranch := &git_model.ProtectedBranch{
			RepoID:   repo.ID,
			RuleName: "release-1.0",
			Priority: 2,
			CanPush:  true,
		}

		err := CreateOrUpdateProtectedBranch(ctx, repo, protectedBranch, git_model.WhitelistOptions{})
		require.NoError(t, err)

		found, err := git_model.GetProtectedBranchRuleByName(ctx, repo.ID, "release-1.0")
		require.NoError(t, err)
		require.NotNil(t, found)
		assert.True(t, found.CanPush)
	})

	t.Run("UpdateExistingProtectedBranch", func(t *testing.T) {
		protectedBranch := &git_model.ProtectedBranch{
			RepoID:   repo.ID,
			RuleName: "update-test",
			Priority: 3,
			CanPush:  false,
		}
		err := git_model.UpdateProtectBranch(ctx, repo, protectedBranch, git_model.WhitelistOptions{})
		require.NoError(t, err)

		protectedBranch.ID = 0
		protectedBranch.CanPush = true

		err = CreateOrUpdateProtectedBranch(ctx, repo, protectedBranch, git_model.WhitelistOptions{})
		require.NoError(t, err)

		found, err := git_model.GetProtectedBranchRuleByName(ctx, repo.ID, "update-test")
		require.NoError(t, err)
		require.NotNil(t, found)
		assert.True(t, found.CanPush)
	})
}