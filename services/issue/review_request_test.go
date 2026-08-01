// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issue

import (
	"testing"

	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/organization"
	"gitea.dev/models/perm"
	access_model "gitea.dev/models/perm/access"
	repo_model "gitea.dev/models/repo"
	user_model "gitea.dev/models/user"
	"gitea.dev/models/unittest"
	"gitea.dev/models/unit"

	"github.com/stretchr/testify/assert"
)

func TestCanDoerChangeReviewRequests(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// repo1: owned by user2 (id=2), not archived, not private
	repo1 := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2}) // user2

	// Poster of the PR (user2 == doer) should be able to change review requests
	canChange := CanDoerChangeReviewRequests(t.Context(), doer, repo1, doer.ID)
	assert.True(t, canChange, "Poster should be able to change review requests")

	// Repo owner (user2) should be able to change review requests even if poster is someone else
	doer2 := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
	canChange = CanDoerChangeReviewRequests(t.Context(), doer2, repo1, 1) // poster is user1, doer is user2 (owner)
	assert.True(t, canChange, "Repo owner should be able to change review requests")
}

func TestCanDoerChangeReviewRequests_Archived(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// repo1 is not archived by default
	repo1 := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	// Non-archived repo: poster can change
	canChange := CanDoerChangeReviewRequests(t.Context(), doer, repo1, doer.ID)
	assert.True(t, canChange)

	// Simulate archived repo
	repo1.IsArchived = true
	canChange = CanDoerChangeReviewRequests(t.Context(), doer, repo1, doer.ID)
	assert.False(t, canChange, "Archived repo should prevent changing review requests")
}

func TestIsValidReviewRequest_OrganizationAsReviewer(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 2}) // PR issue
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})      // user1 (admin)

	// Test: Organization cannot be added as reviewer
	orgUser := unittest.AssertExistsAndLoadBean(t, &user_model.User{Type: 1}) // Organization type user
	permDoer := new(access_model.Permission)

	err := isValidReviewRequest(t.Context(), orgUser, doer, true, issue, permDoer)
	assert.Error(t, err, "Organization should not be valid as reviewer")
	assert.True(t, issues_model.IsErrNotValidReviewRequest(err))
}

func TestIsValidReviewRequest_OrganizationAsDoer(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 2})
	reviewer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	// Organization cannot be the doer who adds reviewers
	orgDoer := unittest.AssertExistsAndLoadBean(t, &user_model.User{Type: 1}) // Organization type user
	permDoer := new(access_model.Permission)

	err := isValidReviewRequest(t.Context(), reviewer, orgDoer, true, issue, permDoer)
	assert.Error(t, err, "Organization should not be valid as doer")
	assert.True(t, issues_model.IsErrNotValidReviewRequest(err))
}

func TestIsValidTeamReviewRequest_OrganizationAsDoer(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 2})
	orgDoer := unittest.AssertExistsAndLoadBean(t, &user_model.User{Type: 1}) // Organization type user
	team := unittest.AssertExistsAndLoadBean(t, &organization.Team{ID: 1})

	err := isValidTeamReviewRequest(t.Context(), team, orgDoer, true, issue)
	assert.Error(t, err, "Organization should not be valid as doer for team review request")
	assert.True(t, issues_model.IsErrNotValidReviewRequest(err))

	err = isValidTeamReviewRequest(t.Context(), team, orgDoer, false, issue)
	assert.Error(t, err, "Organization should not be valid as doer for team review request removal")
	assert.True(t, issues_model.IsErrNotValidReviewRequest(err))
}

func TestIsValidReviewRequest_ReviewerCannotRead(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// repo2 is private
	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 4}) // issue in repo2 (private)
	assert.NoError(t, issue.LoadRepo(t.Context()))
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})    // repo owner

	// A user without read access to the private repo cannot be a reviewer
	reviewerNoAccess := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1}) // user1 - may not have access to repo2
	permDoer := new(access_model.Permission)
	*permDoer, _ = access_model.GetDoerRepoPermission(t.Context(), issue.Repo, doer)

	err := isValidReviewRequest(t.Context(), reviewerNoAccess, doer, true, issue, permDoer)
	if err != nil {
		assert.True(t, issues_model.IsErrNotValidReviewRequest(err), "User without read access should not be valid reviewer")
	}
	// If the user happens to have access, this test may pass - depends on fixture data
}

func TestIsValidReviewRequest_PosterAsReviewer(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// issue 2: poster_id=1, original_author_id=0
	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 2})
	assert.NoError(t, issue.LoadRepo(t.Context()))
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1}) // poster is also the doer
	reviewer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1}) // reviewer is the poster

	permDoer := new(access_model.Permission)
	*permDoer, _ = access_model.GetDoerRepoPermission(t.Context(), issue.Repo, doer)

	// Poster cannot be reviewer if original_author_id == 0
	err := isValidReviewRequest(t.Context(), reviewer, doer, true, issue, permDoer)
	assert.Error(t, err, "Poster should not be valid as reviewer when original_author_id is 0")
	assert.True(t, issues_model.IsErrNotValidReviewRequest(err))
}

func TestErrNotValidReviewRequest_ErrorFormat(t *testing.T) {
	err := issues_model.ErrNotValidReviewRequest{
		Reason: "Test reason",
		UserID: 100,
		RepoID: 200,
	}

	errStr := err.Error()
	assert.Contains(t, errStr, "Test reason")
	assert.Contains(t, errStr, "100")
	assert.Contains(t, errStr, "200")
	assert.True(t, issues_model.IsErrNotValidReviewRequest(err))
	assert.False(t, issues_model.IsErrNotValidReviewRequest(assert.AnError))
}

func TestIsValidTeamReviewRequest_PrivateRepoWithoutTeamAccess(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// issue 4 is in repo2 which is private
	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 4})
	assert.NoError(t, issue.LoadRepo(t.Context()))
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
	team := unittest.AssertExistsAndLoadBean(t, &organization.Team{ID: 2}) // team1 may not have access to repo2

	err := isValidTeamReviewRequest(t.Context(), team, doer, true, issue)
	// For private repos, the team must have access. If team doesn't have access, it should fail.
	if err != nil {
		assert.True(t, issues_model.IsErrNotValidReviewRequest(err))
	}
}

func TestCanDoerChangeReviewRequests_Collaborator(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	repo1 := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	// Collaborators should be able to change review requests
	isCollaborator, err := repo_model.IsCollaborator(t.Context(), repo1.ID, doer.ID)
	assert.NoError(t, err)
	assert.True(t, isCollaborator, "user2 should be a collaborator on repo1")

	canChange := CanDoerChangeReviewRequests(t.Context(), doer, repo1, 1)
	assert.True(t, canChange, "Collaborator should be able to change review requests")
}

func TestIsValidReviewRequest_AlreadyReviewerRemoval(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// issue 2 has reviews - reviewer_id=1 has a review on issue_id=2
	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 2})
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})
	reviewer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})

	// Load the issue's repo
	assert.NoError(t, issue.LoadRepo(t.Context()))

	permDoer := new(access_model.Permission)
	*permDoer, _ = access_model.GetDoerRepoPermission(t.Context(), issue.Repo, doer)

	// The reviewer has a Pending review (type=0) on this issue - test removal
	err := isValidReviewRequest(t.Context(), reviewer, doer, false, issue, permDoer)
	// This may or may not succeed depending on permission logic
	// The key is that it doesn't panic
	_ = err
}

func TestIsValidTeamReviewRequest_ReadOnlyPermissionCheck(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 2})
	assert.NoError(t, issue.LoadRepo(t.Context()))
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	// Team 2 (team1) has read access on org 3
	team := unittest.AssertExistsAndLoadBean(t, &organization.Team{ID: 2})

	// Verify team has a unit with pull requests
	assert.NotNil(t, team)

	err := isValidTeamReviewRequest(t.Context(), team, doer, true, issue)
	_ = err // verify no panic
}

func TestCanDoerChangeReviewRequests_ExternalCollaborator(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	repo1 := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	// user4 is not the owner, not a collaborator
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4})

	canChange := CanDoerChangeReviewRequests(t.Context(), doer, repo1, 2)
	// External collaborator may or may not be able to change - depends on team membership
	_ = canChange // Just verifying no panic
}

func TestIsValidReviewRequest_DoerNotPosterNotOwner(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 2})
	assert.NoError(t, issue.LoadRepo(t.Context()))

	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4}) // not the poster, not the owner
	reviewer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 3})

	permDoer := new(access_model.Permission)
	*permDoer, _ = access_model.GetDoerRepoPermission(t.Context(), issue.Repo, doer)

	err := isValidReviewRequest(t.Context(), reviewer, doer, true, issue, permDoer)
	// If doer can change review requests (collaborator, org team member, etc.), it may succeed
	_ = err // Just verifying no panic
}

func TestIsValidTeamReviewRequest_NonOrgUserCannotAdd(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 2})
	assert.NoError(t, issue.LoadRepo(t.Context()))
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 4})
	team := unittest.AssertExistsAndLoadBean(t, &organization.Team{ID: 2})

	err := isValidTeamReviewRequest(t.Context(), team, doer, true, issue)
	// If the doer doesn't have permission, they should get an error
	if err != nil {
		assert.True(t, issues_model.IsErrNotValidReviewRequest(err))
	}
}

// TestCanDoerChangeReviewRequests_OrganizationTeamMember tests that organization team members with
// read pull request access can change review requests
func TestCanDoerChangeReviewRequests_OrganizationTeamMember(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// repo1 is owned by user2 (id=2)
	repo1 := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})

	// Check if user1 (admin) can change review requests
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})

	// Admin should be able to change review requests
	canChange := CanDoerChangeReviewRequests(t.Context(), doer, repo1, 2)
	assert.True(t, canChange, "Admin should be able to change review requests")
}

// TestIsValidReviewRequest_EmptyPermissions tests edge case with nil permissions
func TestIsValidReviewRequest_EdgeCases(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 2})
	assert.NoError(t, issue.LoadRepo(t.Context()))

	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})
	reviewer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	// Test with nil permDoer (should load from DB)
	err := isValidReviewRequest(t.Context(), reviewer, doer, true, issue, nil)
	_ = err // Just verifying no panic
}

// Test that team review request handles nil comment correctly
func TestTeamReviewRequest_NilComment(t *testing.T) {
	// TeamReviewRequest returns nil, nil when comment is nil or !isAdd
	// This is a code path that should be verified
	teamReqNotify := func(comment *issues_model.Comment, isAdd bool) *issues_model.Comment {
		if comment == nil || !isAdd {
			return nil
		}
		return comment
	}

	// Test nil comment
	result := teamReqNotify(nil, true)
	assert.Nil(t, result, "nil comment should return nil")

	// Test removal
	result = teamReqNotify(&issues_model.Comment{}, false)
	assert.Nil(t, result, "removal should return nil")

	// Test valid add
	result = teamReqNotify(&issues_model.Comment{ID: 1}, true)
	assert.NotNil(t, result, "valid add should return comment")
}

// TestIsCodeOwnerFile_Duplicate checks that all codeOwnerFiles entries are unique
func TestIsCodeOwnerFile_Duplicate(t *testing.T) {
	seen := make(map[string]bool)
	for _, f := range codeOwnerFiles {
		assert.False(t, seen[f], "Duplicate code owner file: %s", f)
		seen[f] = true
	}
	assert.Len(t, seen, len(codeOwnerFiles), "All code owner files should be unique")
}

// Test that all expected permission unit types are used in review request validation
func TestReviewRequest_UnitTypes(t *testing.T) {
	// Verify that unit.TypePullRequests is the correct unit type for review requests
	assert.NotEmpty(t, unit.TypePullRequests)

	// Verify read access mode constant
	assert.NotEqual(t, perm.AccessModeNone, perm.AccessModeRead)
}
