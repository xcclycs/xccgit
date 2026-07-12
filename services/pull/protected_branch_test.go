// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pull

import (
	"testing"

	git_model "gitea.dev/models/git"
	issues_model "gitea.dev/models/issues"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"

	"github.com/stretchr/testify/assert"
)

func TestCreateOrUpdateProtectedBranch_PlainBranch(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})

	// Create a protected branch rule for a plain branch name
	protectBranch := &git_model.ProtectedBranch{
		RepoID:       repo.ID,
		RuleName:     "master",
		CanPush:      true,
		EnableWhitelist: true,
		WhitelistUserIDs: []int64{2},
	}

	whitelistOptions := git_model.WhitelistOptions{
		UserIDs: []int64{2},
	}

	err := CreateOrUpdateProtectedBranch(t.Context(), repo, protectBranch, whitelistOptions)
	assert.NoError(t, err)

	// Verify the protected branch was created
	savedBranch := unittest.AssertExistsAndLoadBean(t, &git_model.ProtectedBranch{
		RepoID:   repo.ID,
		RuleName: "master",
	})
	assert.Equal(t, protectBranch.CanPush, savedBranch.CanPush)
	assert.Equal(t, whitelistOptions.UserIDs, savedBranch.WhitelistUserIDs)
}

func TestCreateOrUpdateProtectedBranch_WildcardRule(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})

	// Create a protected branch rule with wildcard pattern
	protectBranch := &git_model.ProtectedBranch{
		RepoID:       repo.ID,
		RuleName:     "release/*", // Wildcard pattern
		CanPush:      false,
		EnableWhitelist: false,
	}

	whitelistOptions := git_model.WhitelistOptions{}

	err := CreateOrUpdateProtectedBranch(t.Context(), repo, protectBranch, whitelistOptions)
	assert.NoError(t, err)

	// Verify the protected branch rule was created
	savedBranch := unittest.AssertExistsAndLoadBean(t, &git_model.ProtectedBranch{
		RepoID:   repo.ID,
		RuleName: "release/*",
	})
	assert.False(t, savedBranch.CanPush)
}

func TestCheckPRsForBaseBranch(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})

	// Check PRs for the master branch
	err := CheckPRsForBaseBranch(t.Context(), repo, "master")
	assert.NoError(t, err)

	// Verify that existing PRs targeting master branch are checked
	// PR 3 targets master branch in repo 1
	pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{ID: 3})
	assert.Equal(t, repo.ID, pr.BaseRepoID)
	assert.Equal(t, "master", pr.BaseBranch)
}

func TestProtectedBranchMergePermission(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	// Create a protected branch that requires whitelist
	protectBranch := &git_model.ProtectedBranch{
		RepoID:           repo.ID,
		RuleName:         "protected-branch",
		CanPush:          false,
		EnableWhitelist:  true,
		WhitelistUserIDs: []int64{2}, // User 2 is in whitelist
		EnableMergeWhitelist: true,
		MergeWhitelistUserIDs: []int64{2},
	}

	err := git_model.UpdateProtectBranch(t.Context(), repo, protectBranch, git_model.WhitelistOptions{
		UserIDs: []int64{2},
	})
	assert.NoError(t, err)

	// Verify user 2 is allowed to push to protected branch
	canPush, err := git_model.CanUserPush(t.Context(), protectBranch, repo, doer)
	assert.NoError(t, err)
	assert.True(t, canPush)

	// Verify user 2 is allowed to merge to protected branch
	pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{ID: 3})
	pr.BaseBranch = "protected-branch"
	pr.ProtectedBranch = protectBranch

	allowed, err := git_model.IsUserAllowedToMerge(t.Context(), pr, protectBranch, repo, doer)
	assert.NoError(t, err)
	assert.True(t, allowed)
}

func TestProtectedBranchUnauthorizedUser(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 5}) // User not in whitelist

	// Create a protected branch that requires whitelist
	protectBranch := &git_model.ProtectedBranch{
		RepoID:           repo.ID,
		RuleName:         "protected-branch-2",
		CanPush:          false,
		EnableWhitelist:  true,
		WhitelistUserIDs: []int64{2}, // Only user 2 is allowed
		EnableMergeWhitelist: true,
		MergeWhitelistUserIDs: []int64{2},
	}

	err := git_model.UpdateProtectBranch(t.Context(), repo, protectBranch, git_model.WhitelistOptions{
		UserIDs: []int64{2},
	})
	assert.NoError(t, err)

	// Verify user 5 is not allowed to push
	canPush, err := git_model.CanUserPush(t.Context(), protectBranch, repo, doer)
	assert.NoError(t, err)
	assert.False(t, canPush)

	// Verify user 5 is not allowed to merge
	pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{ID: 3})
	pr.BaseBranch = "protected-branch-2"
	pr.ProtectedBranch = protectBranch

	allowed, err := git_model.IsUserAllowedToMerge(t.Context(), pr, protectBranch, repo, doer)
	assert.NoError(t, err)
	assert.False(t, allowed)
}