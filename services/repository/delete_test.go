// Copyright 2017 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repository_test

import (
	"testing"

	"gitea.dev/models/organization"
	issues_model "gitea.dev/models/issues"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	repo_service "gitea.dev/services/repository"

	"github.com/stretchr/testify/assert"
)

func TestTeam_HasRepository(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	test := func(teamID, repoID int64, expected bool) {
		team := unittest.AssertExistsAndLoadBean(t, &organization.Team{ID: teamID})
		assert.Equal(t, expected, repo_service.HasRepository(t.Context(), team, repoID))
	}
	test(1, 1, false)
	test(1, 3, true)
	test(1, 5, true)
	test(1, unittest.NonexistentID, false)

	test(2, 3, true)
	test(2, 5, false)
}

func TestTeam_RemoveRepository(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	testSuccess := func(teamID, repoID int64) {
		team := unittest.AssertExistsAndLoadBean(t, &organization.Team{ID: teamID})
		assert.NoError(t, repo_service.RemoveRepositoryFromTeam(t.Context(), team, repoID))
		unittest.AssertNotExistsBean(t, &organization.TeamRepo{TeamID: teamID, RepoID: repoID})
		unittest.CheckConsistencyFor(t, &organization.Team{ID: teamID}, &repo_model.Repository{ID: repoID})
	}
	testSuccess(2, 3)
	testSuccess(2, 5)
	testSuccess(1, unittest.NonexistentID)
}

func TestDeleteOwnerRepositoriesDirectly(t *testing.T) {
	unittest.PrepareTestEnv(t)

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	assert.NoError(t, repo_service.DeleteOwnerRepositoriesDirectly(t.Context(), user))
}

func TestDeleteRepositoryWithIssuesAndPulls(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Repository 1 has issues and pull requests
	repoID := int64(1)
	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: repoID})

	// Verify repository has issues before deletion
	issues := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{RepoID: repoID})
	assert.NotNil(t, issues)

	err := repo_service.DeleteRepositoryDirectly(t.Context(), repoID)
	assert.NoError(t, err)

	// Verify repository is deleted
	unittest.AssertNotExistsBean(t, &repo_model.Repository{ID: repoID})

	// Verify related issues are deleted
	unittest.AssertNotExistsBean(t, &issues_model.Issue{RepoID: repoID})

	// Verify user repo count decreased
	owner := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: repo.OwnerID})
	assert.Equal(t, owner.NumRepos, unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: repo.OwnerID}).NumRepos)
}

func TestDeleteForkRepository(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Repository 8 is a fork of repository 1
	forkRepoID := int64(8)
	forkRepo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: forkRepoID})
	assert.True(t, forkRepo.IsFork)

	parentRepo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: forkRepo.ForkID})
	initialForkCount := parentRepo.NumForks

	err := repo_service.DeleteRepositoryDirectly(t.Context(), forkRepoID)
	assert.NoError(t, err)

	// Verify fork repository is deleted
	unittest.AssertNotExistsBean(t, &repo_model.Repository{ID: forkRepoID})

	// Verify parent repo fork count decreased
	parentRepoAfter := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: forkRepo.ForkID})
	assert.Equal(t, initialForkCount-1, parentRepoAfter.NumForks)
}

func TestDeleteNonExistentRepository(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	nonExistentID := int64(99999)
	err := repo_service.DeleteRepositoryDirectly(t.Context(), nonExistentID)
	assert.Error(t, err)
	assert.True(t, repo_model.IsErrRepoNotExist(err))
}
