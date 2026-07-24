// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package automergequeue

import (
	"context"
	"testing"

	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/unittest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	unittest.MainTest(m)
}

func TestStartPRCheckAndAutoMerge_NilPR(t *testing.T) {
	// Test with nil pull request
	StartPRCheckAndAutoMerge(t.Context(), nil)
	// Should not panic and return early
}

func TestStartPRCheckAndAutoMerge_MergedPR(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Load a merged PR
	pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{ID: 1})
	require.NoError(t, pr.LoadIssue(t.Context()))

	// Should return early for merged PRs
	StartPRCheckAndAutoMerge(t.Context(), pr)
	// Function should return early without error
}

func TestStartPRCheckAndAutoMerge_InvalidPR(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Create invalid PR
	pr := &issues_model.PullRequest{
		ID:        99999,
		HasMerged: false,
		Status:    issues_model.PullRequestStatusMergeable,
	}

	// Should handle gracefully
	StartPRCheckAndAutoMerge(t.Context(), pr)
}

func TestStartPRCheckAndAutoMerge_LoadBaseRepoFailure(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Create PR with invalid BaseRepo
	pr := &issues_model.PullRequest{
		ID:         1,
		BaseRepoID: 99999,
		HasMerged:  false,
		Status:     issues_model.PullRequestStatusMergeable,
	}

	// Should handle error gracefully
	StartPRCheckAndAutoMerge(t.Context(), pr)
}

func TestStartPRCheckAndAutoMerge_ContextCancellation(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{ID: 2})

	// Test with cancelled context
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	// Should handle gracefully
	StartPRCheckAndAutoMerge(ctx, pr)
}

func TestAddToQueue_NilQueue(t *testing.T) {
	// Save original queue
	originalQueue := AutoMergeQueue
	AutoMergeQueue = nil
	defer func() {
		AutoMergeQueue = originalQueue
	}()

	// Should not panic with nil queue
	pr := &issues_model.PullRequest{ID: 1}
	AddToQueue(pr, "test-sha")
}

func TestStartPRCheckAndAutoMerge_NonMergeablePR(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{ID: 2})
	require.NoError(t, pr.LoadIssue(t.Context()))

	// Set status to non-mergeable
	pr.Status = issues_model.PullRequestStatusChecking

	// Should return early
	StartPRCheckAndAutoMerge(t.Context(), pr)
}

func TestStartPRCheckAndAutoMerge_ValidPR(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{ID: 2})
	require.NoError(t, pr.LoadIssue(t.Context()))
	pr.HasMerged = false
	pr.Status = issues_model.PullRequestStatusMergeable

	// This will attempt to open git repo, which may fail in test environment
	// But the function should handle errors gracefully
	StartPRCheckAndAutoMerge(t.Context(), pr)
}

func TestStartPRCheckAndAutoMerge_InvalidHeadRef(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	pr := unittest.AssertExistsAndLoadBean(t, &issues_model.PullRequest{ID: 2})
	require.NoError(t, pr.LoadIssue(t.Context()))

	// Modify to invalid state
	pr.HeadBranch = "non-existent-branch"

	// Should handle gracefully when git operations fail
	StartPRCheckAndAutoMerge(t.Context(), pr)
}