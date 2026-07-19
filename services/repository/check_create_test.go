// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repository

import (
	"testing"

	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"

	"github.com/stretchr/testify/assert"
)

func TestCheckCreateRepository(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	testCases := []struct {
		name              string
		doerID            int64
		ownerID           int64
		repoName          string
		overwriteOrAdopt  bool
		wantErr           bool
		wantErrType       interface{}
	}{
		{
			name:             "valid creation with proper permissions",
			doerID:           2,
			ownerID:          2,
			repoName:         "new-valid-repo",
			overwriteOrAdopt: false,
			wantErr:          false,
		},
		{
			name:        "user without permission to create repo",
			doerID:      5,
			ownerID:     2,
			repoName:    "new-repo",
			wantErr:     true,
			wantErrType: repo_model.ErrReachLimitOfRepo{},
		},
		{
			name:        "invalid repository name",
			doerID:      2,
			ownerID:     2,
			repoName:    ".git",
			wantErr:     true,
		},
		{
			name:        "repository already exists in database",
			doerID:      2,
			ownerID:     2,
			repoName:    "repo1",
			wantErr:     true,
			wantErrType: repo_model.ErrRepoAlreadyExist{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			doer, err := user_model.GetUserByID(t.Context(), tc.doerID)
			assert.NoError(t, err)

			owner, err := user_model.GetUserByID(t.Context(), tc.ownerID)
			assert.NoError(t, err)

			err = CheckCreateRepository(t.Context(), doer, owner, tc.repoName, tc.overwriteOrAdopt)

			if tc.wantErr {
				assert.Error(t, err)
				if tc.wantErrType != nil {
					assert.IsType(t, tc.wantErrType, err)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCheckCreateRepository_OrganizationOwner(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// org3 is owned by user2
	doer, err := user_model.GetUserByID(t.Context(), 2)
	assert.NoError(t, err)

	org, err := user_model.GetUserByID(t.Context(), 3)
	assert.NoError(t, err)

	// user2 should be able to create repo in org3
	err = CheckCreateRepository(t.Context(), doer, org, "new-org-repo", false)
	assert.NoError(t, err)
}

func TestCheckCreateRepository_NonOrgMember(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// user4 is not a member of org3
	doer, err := user_model.GetUserByID(t.Context(), 4)
	assert.NoError(t, err)

	org, err := user_model.GetUserByID(t.Context(), 3)
	assert.NoError(t, err)

	// user4 should not be able to create repo in org3
	err = CheckCreateRepository(t.Context(), doer, org, "new-org-repo", false)
	assert.Error(t, err)
	assert.IsType(t, repo_model.ErrReachLimitOfRepo{}, err)
}