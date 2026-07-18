// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	git_model "gitea.dev/models/git"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/setting"
	api "gitea.dev/modules/structs"
	"gitea.dev/services/pull"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPICreateOrUpdateProtectedBranch(t *testing.T) {
	onGiteaRun(t, func(t *testing.T, u *url.URL) {
		repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
		owner := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: repo.OwnerID})

		// Create a session
		session := loginUser(t, owner.Name)
		token := getTokenForLoggedInUser(t, session, setting.Authentication.Scope, 'all')

		// Test creating a protected branch with plain branch name
		t.Run("create plain branch protection", func(t *testing.T) {
			branchName := "protected-branch"
			protectBranch := &git_model.ProtectedBranch{
				RepoID:       repo.ID,
				RuleName:     branchName,
				EnablePush:   true,
				EnableMerge:  true,
				EnableStatusCheck: true,
				StatusCheckContexts: []string{"ci/test"},
			}

			// Create via API
			req := NewRequestWithJSON(t, "POST", fmt.Sprintf("/api/v1/repos/%s/%s/branches/%s/protection", owner.Name, repo.Name, branchName),
				protectBranch).AddTokenAuth(token)
			resp := MakeRequest(t, req, http.StatusOK)
			defer resp.Body.Close()

			// Verify creation
			var apiBranch api.BranchProtection
			DecodeJSON(t, resp, &apiBranch)
			assert.Equal(t, branchName, apiBranch.BranchName)
			assert.True(t, apiBranch.EnablePush)

			// Verify database state
			dbProtect, err := git_model.GetProtectedBranchBy(t.Context(), repo.ID, branchName)
			require.NoError(t, err)
			assert.NotNil(t, dbProtect)
			assert.Equal(t, branchName, dbProtect.RuleName)
		})

		// Test creating a protected branch with glob pattern
		t.Run("create wildcard branch protection", func(t *testing.T) {
			ruleName := "release/*"
			protectBranch := &git_model.ProtectedBranch{
				RepoID:       repo.ID,
				RuleName:     ruleName,
				EnablePush:   false,
				EnableMerge:  true,
			}

			req := NewRequestWithJSON(t, "POST", fmt.Sprintf("/api/v1/repos/%s/%s/branches/protections", owner.Name, repo.Name),
				protectBranch).AddTokenAuth(token)
			resp := MakeRequest(t, req, http.StatusCreated)
			defer resp.Body.Close()

			var apiBranch api.BranchProtection
			DecodeJSON(t, resp, &apiBranch)
			assert.Equal(t, ruleName, apiBranch.RuleName)
		})

		// Test updating an existing protected branch
		t.Run("update protected branch", func(t *testing.T) {
			branchName := "update-test"
			
			// Create first
			protectBranch := &git_model.ProtectedBranch{
				RepoID:      repo.ID,
				RuleName:    branchName,
				EnablePush:  true,
				EnableMerge: false,
			}
			req := NewRequestWithJSON(t, "POST", fmt.Sprintf("/api/v1/repos/%s/%s/branches/%s/protection", owner.Name, repo.Name, branchName),
				protectBranch).AddTokenAuth(token)
			MakeRequest(t, req, http.StatusOK)

			// Update
			protectBranch.EnablePush = false
			protectBranch.EnableMerge = true
			protectBranch.EnableStatusCheck = true
			protectBranch.StatusCheckContexts = []string{"test1", "test2"}

			req = NewRequestWithJSON(t, "PATCH", fmt.Sprintf("/api/v1/repos/%s/%s/branches/%s/protection", owner.Name, repo.Name, branchName),
				protectBranch).AddTokenAuth(token)
			resp := MakeRequest(t, req, http.StatusOK)
			defer resp.Body.Close()

			var apiBranch api.BranchProtection
			DecodeJSON(t, resp, &apiBranch)
			assert.False(t, apiBranch.EnablePush)
			assert.True(t, apiBranch.EnableMerge)
			assert.True(t, apiBranch.EnableStatusCheck)
		})

		// Test deleting a protected branch
		t.Run("delete protected branch", func(t *testing.T) {
			branchName := "delete-test"
			
			// Create first
			protectBranch := &git_model.ProtectedBranch{
				RepoID:   repo.ID,
				RuleName: branchName,
			}
			req := NewRequestWithJSON(t, "POST", fmt.Sprintf("/api/v1/repos/%s/%s/branches/%s/protection", owner.Name, repo.Name, branchName),
				protectBranch).AddTokenAuth(token)
			MakeRequest(t, req, http.StatusOK)

			// Delete
			req = NewRequest(t, "DELETE", fmt.Sprintf("/api/v1/repos/%s/%s/branches/%s/protection", owner.Name, repo.Name, branchName)).
				AddTokenAuth(token)
			MakeRequest(t, req, http.StatusNoContent)

			// Verify deletion
			_, err := git_model.GetProtectedBranchBy(t.Context(), repo.ID, branchName)
			assert.Error(t, err)
		})

		// Test with whitelist options
		t.Run("create with whitelist", func(t *testing.T) {
			branchName := "whitelist-test"
			user2 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
			
			protectBranch := &git_model.ProtectedBranch{
				RepoID:            repo.ID,
				RuleName:          branchName,
				EnablePush:        true,
				EnableWhitelist:   true,
				PushWhitelistUserIDs: []int64{user2.ID},
			}

			whitelistOpts := git_model.WhitelistOptions{
				UserIDs: []int64{user2.ID},
			}

			// Create directly via service
			err := pull.CreateOrUpdateProtectedBranch(t.Context(), repo, protectBranch, whitelistOpts)
			require.NoError(t, err)

			// Verify whitelist
			dbProtect, err := git_model.GetProtectedBranchBy(t.Context(), repo.ID, branchName)
			require.NoError(t, err)
			assert.Contains(t, dbProtect.PushWhitelistUserIDs, user2.ID)
		})
	})
}