// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package webhook

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllEvents(t *testing.T) {
	events := AllEvents()
	assert.NotEmpty(t, events)

	eventSet := make(map[HookEventType]bool)
	for _, evt := range events {
		eventSet[evt] = true
	}

	expectedCoreEvents := []HookEventType{
		HookEventCreate,
		HookEventDelete,
		HookEventFork,
		HookEventPush,
		HookEventIssues,
		HookEventIssueAssign,
		HookEventIssueLabel,
		HookEventIssueMilestone,
		HookEventIssueComment,
		HookEventPullRequest,
		HookEventPullRequestAssign,
		HookEventPullRequestLabel,
		HookEventPullRequestMilestone,
		HookEventPullRequestComment,
		HookEventPullRequestReviewApproved,
		HookEventPullRequestReviewRejected,
		HookEventPullRequestReviewComment,
		HookEventPullRequestSync,
		HookEventPullRequestReviewRequest,
		HookEventWiki,
		HookEventRepository,
		HookEventRelease,
		HookEventPackage,
		HookEventStatus,
		HookEventWorkflowRun,
		HookEventWorkflowJob,
	}

	for _, evt := range expectedCoreEvents {
		assert.True(t, eventSet[evt], "expected event %s to be in AllEvents()", evt)
	}

	seen := make(map[HookEventType]bool)
	for _, evt := range events {
		assert.False(t, seen[evt], "duplicate event %s in AllEvents()", evt)
		seen[evt] = true
	}
}

func TestHookEventTypeEvent(t *testing.T) {
	tests := []struct {
		eventType HookEventType
		expected  string
	}{
		{HookEventCreate, "create"},
		{HookEventDelete, "delete"},
		{HookEventFork, "fork"},
		{HookEventPush, "push"},
		{HookEventWiki, "wiki"},
		{HookEventRepository, "repository"},
		{HookEventRelease, "release"},
		{HookEventPackage, "package"},
		{HookEventStatus, "status"},
		{HookEventSchedule, "schedule"},
		{HookEventWorkflowRun, "workflow_run"},
		{HookEventWorkflowJob, "workflow_job"},

		{HookEventIssues, "issues"},
		{HookEventIssueAssign, "issues"},
		{HookEventIssueLabel, "issues"},
		{HookEventIssueMilestone, "issues"},

		{HookEventPullRequest, "pull_request"},
		{HookEventPullRequestAssign, "pull_request"},
		{HookEventPullRequestLabel, "pull_request"},
		{HookEventPullRequestMilestone, "pull_request"},
		{HookEventPullRequestSync, "pull_request"},
		{HookEventPullRequestReviewRequest, "pull_request"},

		{HookEventIssueComment, "issue_comment"},
		{HookEventPullRequestComment, "issue_comment"},

		{HookEventPullRequestReviewApproved, "pull_request_approved"},
		{HookEventPullRequestReviewRejected, "pull_request_rejected"},
		{HookEventPullRequestReviewComment, "pull_request_comment"},
	}

	for _, tt := range tests {
		t.Run(string(tt.eventType), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.eventType.Event())
		})
	}
}

func TestHookEventTypeIsPullRequest(t *testing.T) {
	tests := []struct {
		eventType HookEventType
		expected  bool
	}{
		{HookEventPullRequest, true},
		{HookEventPullRequestAssign, true},
		{HookEventPullRequestLabel, true},
		{HookEventPullRequestMilestone, true},
		{HookEventPullRequestSync, true},
		{HookEventPullRequestReviewRequest, true},

		{HookEventPush, false},
		{HookEventIssues, false},
		{HookEventIssueComment, false},
		{HookEventPullRequestReviewApproved, false},
		{HookEventPullRequestReviewRejected, false},
		{HookEventPullRequestReviewComment, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.eventType), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.eventType.IsPullRequest())
		})
	}
}

func TestHookEventTypeIsPullRequestReview(t *testing.T) {
	tests := []struct {
		eventType HookEventType
		expected  bool
	}{
		{HookEventPullRequestReviewApproved, true},
		{HookEventPullRequestReviewRejected, true},
		{HookEventPullRequestReviewComment, true},

		{HookEventPullRequest, false},
		{HookEventPullRequestAssign, false},
		{HookEventIssues, false},
		{HookEventPush, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.eventType), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.eventType.IsPullRequestReview())
		})
	}
}

func TestHookEventsGet(t *testing.T) {
	he := HookEvents{
		HookEventPush:   true,
		HookEventIssues: false,
	}

	assert.True(t, he.Get(HookEventPush))
	assert.False(t, he.Get(HookEventIssues))
	assert.False(t, he.Get(HookEventPullRequest))
}
