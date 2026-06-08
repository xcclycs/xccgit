// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package webhook_test

import (
	"testing"

	"gitea.dev/modules/webhook"

	"github.com/stretchr/testify/assert"
)

func TestHookEventType_Event(t *testing.T) {
	// Group events should collapse to their parent event name.
	issueGroup := []webhook.HookEventType{
		webhook.HookEventIssues,
		webhook.HookEventIssueAssign,
		webhook.HookEventIssueLabel,
		webhook.HookEventIssueMilestone,
	}
	for _, evt := range issueGroup {
		assert.Equalf(t, "issues", evt.Event(), "expected %q to map to \"issues\"", evt)
	}

	prGroup := []webhook.HookEventType{
		webhook.HookEventPullRequest,
		webhook.HookEventPullRequestAssign,
		webhook.HookEventPullRequestLabel,
		webhook.HookEventPullRequestMilestone,
		webhook.HookEventPullRequestSync,
		webhook.HookEventPullRequestReviewRequest,
	}
	for _, evt := range prGroup {
		assert.Equalf(t, "pull_request", evt.Event(), "expected %q to map to \"pull_request\"", evt)
	}

	// Comment events for issue and pull-request are grouped.
	assert.Equal(t, "issue_comment", webhook.HookEventIssueComment.Event())
	assert.Equal(t, "issue_comment", webhook.HookEventPullRequestComment.Event())

	// PR review sub-events keep their distinct event names so consumers can
	// dispatch on them.
	assert.Equal(t, "pull_request_approved", webhook.HookEventPullRequestReviewApproved.Event())
	assert.Equal(t, "pull_request_rejected", webhook.HookEventPullRequestReviewRejected.Event())
	assert.Equal(t, "pull_request_comment", webhook.HookEventPullRequestReviewComment.Event())

	// Unknown / pass-through events keep their stringified type.
	passThrough := []webhook.HookEventType{
		webhook.HookEventCreate,
		webhook.HookEventDelete,
		webhook.HookEventFork,
		webhook.HookEventPush,
		webhook.HookEventWiki,
		webhook.HookEventRepository,
		webhook.HookEventRelease,
		webhook.HookEventPackage,
		webhook.HookEventStatus,
		webhook.HookEventSchedule,
		webhook.HookEventWorkflowRun,
		webhook.HookEventWorkflowJob,
		webhook.HookEventPullRequestReview, // FIXME: documented as ambiguous
	}
	for _, evt := range passThrough {
		assert.Equalf(t, string(evt), evt.Event(), "expected pass-through for %q", evt)
	}
}

func TestHookEventType_IsPullRequest(t *testing.T) {
	prEvents := []webhook.HookEventType{
		webhook.HookEventPullRequest,
		webhook.HookEventPullRequestAssign,
		webhook.HookEventPullRequestLabel,
		webhook.HookEventPullRequestMilestone,
		webhook.HookEventPullRequestSync,
		webhook.HookEventPullRequestReviewRequest,
	}
	for _, evt := range prEvents {
		assert.Truef(t, evt.IsPullRequest(), "expected %q to be a pull request event", evt)
	}

	// PR review sub-events have their own Event() value, so they must NOT
	// be considered plain pull_request events.
	reviewEvents := []webhook.HookEventType{
		webhook.HookEventPullRequestReviewApproved,
		webhook.HookEventPullRequestReviewRejected,
		webhook.HookEventPullRequestReviewComment,
		webhook.HookEventPullRequestReview,
	}
	for _, evt := range reviewEvents {
		assert.Falsef(t, evt.IsPullRequest(), "expected %q to NOT be a pull request event", evt)
	}

	nonPREvents := []webhook.HookEventType{
		webhook.HookEventCreate,
		webhook.HookEventPush,
		webhook.HookEventIssues,
		webhook.HookEventIssueComment,
		webhook.HookEventRelease,
	}
	for _, evt := range nonPREvents {
		assert.Falsef(t, evt.IsPullRequest(), "expected %q to NOT be a pull request event", evt)
	}
}

func TestHookEventType_IsPullRequestReview(t *testing.T) {
	reviewEvents := []webhook.HookEventType{
		webhook.HookEventPullRequestReviewApproved,
		webhook.HookEventPullRequestReviewRejected,
		webhook.HookEventPullRequestReviewComment,
	}
	for _, evt := range reviewEvents {
		assert.Truef(t, evt.IsPullRequestReview(), "expected %q to be a pull request review event", evt)
	}

	// The "group" pull_request_review constant must NOT match (FIXME note in
	// type.go states it is intentionally ambiguous).
	assert.False(t, webhook.HookEventPullRequestReview.IsPullRequestReview())

	nonReviewEvents := []webhook.HookEventType{
		webhook.HookEventPullRequest,
		webhook.HookEventPullRequestSync,
		webhook.HookEventPullRequestComment,
		webhook.HookEventIssues,
		webhook.HookEventPush,
	}
	for _, evt := range nonReviewEvents {
		assert.Falsef(t, evt.IsPullRequestReview(), "expected %q to NOT be a pull request review event", evt)
	}
}

func TestHookEvents_Get(t *testing.T) {
	he := webhook.HookEvents{
		webhook.HookEventPush:    true,
		webhook.HookEventRelease: false,
	}
	assert.True(t, he.Get(webhook.HookEventPush))
	assert.False(t, he.Get(webhook.HookEventRelease))
	// Missing key should default to false (zero value of bool).
	assert.False(t, he.Get(webhook.HookEventCreate))
}

func TestAllEvents_ContainsEveryConst(t *testing.T) {
	// This guards against adding a new HookEventType constant without also
	// listing it in AllEvents() (a documented requirement of type.go).
	expected := []webhook.HookEventType{
		webhook.HookEventCreate,
		webhook.HookEventDelete,
		webhook.HookEventFork,
		webhook.HookEventPush,
		webhook.HookEventIssues,
		webhook.HookEventIssueAssign,
		webhook.HookEventIssueLabel,
		webhook.HookEventIssueMilestone,
		webhook.HookEventIssueComment,
		webhook.HookEventPullRequest,
		webhook.HookEventPullRequestAssign,
		webhook.HookEventPullRequestLabel,
		webhook.HookEventPullRequestMilestone,
		webhook.HookEventPullRequestComment,
		webhook.HookEventPullRequestReviewApproved,
		webhook.HookEventPullRequestReviewRejected,
		webhook.HookEventPullRequestReviewComment,
		webhook.HookEventPullRequestSync,
		webhook.HookEventPullRequestReviewRequest,
		webhook.HookEventWiki,
		webhook.HookEventRepository,
		webhook.HookEventRelease,
		webhook.HookEventPackage,
		webhook.HookEventStatus,
		webhook.HookEventWorkflowRun,
		webhook.HookEventWorkflowJob,
	}
	assert.Equal(t, expected, webhook.AllEvents())
}
