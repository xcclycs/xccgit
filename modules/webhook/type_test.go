// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package webhook

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllEvents(t *testing.T) {
	events := AllEvents()
	assert.NotEmpty(t, events)
	
	expectedEvents := []HookEventType{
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
	assert.Equal(t, expectedEvents, events)
}

func TestHookEventType_Event(t *testing.T) {
	testCases := []struct {
		name     string
		event    HookEventType
		expected string
	}{
		{"Push", HookEventPush, "push"},
		{"Create", HookEventCreate, "create"},
		{"Delete", HookEventDelete, "delete"},
		{"Fork", HookEventFork, "fork"},
		{"Issues", HookEventIssues, "issues"},
		{"IssueAssign", HookEventIssueAssign, "issues"},
		{"IssueLabel", HookEventIssueLabel, "issues"},
		{"IssueMilestone", HookEventIssueMilestone, "issues"},
		{"IssueComment", HookEventIssueComment, "issue_comment"},
		{"PullRequest", HookEventPullRequest, "pull_request"},
		{"PullRequestAssign", HookEventPullRequestAssign, "pull_request"},
		{"PullRequestLabel", HookEventPullRequestLabel, "pull_request"},
		{"PullRequestMilestone", HookEventPullRequestMilestone, "pull_request"},
		{"PullRequestComment", HookEventPullRequestComment, "issue_comment"},
		{"PullRequestSync", HookEventPullRequestSync, "pull_request"},
		{"PullRequestReviewRequest", HookEventPullRequestReviewRequest, "pull_request"},
		{"PullRequestReviewApproved", HookEventPullRequestReviewApproved, "pull_request_approved"},
		{"PullRequestReviewRejected", HookEventPullRequestReviewRejected, "pull_request_rejected"},
		{"PullRequestReviewComment", HookEventPullRequestReviewComment, "pull_request_comment"},
		{"Wiki", HookEventWiki, "wiki"},
		{"Repository", HookEventRepository, "repository"},
		{"Release", HookEventRelease, "release"},
		{"Package", HookEventPackage, "package"},
		{"Status", HookEventStatus, "status"},
		{"Schedule", HookEventSchedule, "schedule"},
		{"WorkflowRun", HookEventWorkflowRun, "workflow_run"},
		{"WorkflowJob", HookEventWorkflowJob, "workflow_job"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.event.Event())
		})
	}
}

func TestHookEventType_IsPullRequest(t *testing.T) {
	testCases := []struct {
		name     string
		event    HookEventType
		expected bool
	}{
		{"PullRequest", HookEventPullRequest, true},
		{"PullRequestAssign", HookEventPullRequestAssign, true},
		{"PullRequestLabel", HookEventPullRequestLabel, true},
		{"PullRequestMilestone", HookEventPullRequestMilestone, true},
		{"PullRequestSync", HookEventPullRequestSync, true},
		{"PullRequestReviewRequest", HookEventPullRequestReviewRequest, true},
		{"Push", HookEventPush, false},
		{"Issues", HookEventIssues, false},
		{"IssueComment", HookEventIssueComment, false},
		{"PullRequestComment", HookEventPullRequestComment, false},
		{"PullRequestReviewApproved", HookEventPullRequestReviewApproved, false},
		{"Release", HookEventRelease, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.event.IsPullRequest())
		})
	}
}

func TestHookEventType_IsPullRequestReview(t *testing.T) {
	testCases := []struct {
		name     string
		event    HookEventType
		expected bool
	}{
		{"PullRequestReviewApproved", HookEventPullRequestReviewApproved, true},
		{"PullRequestReviewRejected", HookEventPullRequestReviewRejected, true},
		{"PullRequestReviewComment", HookEventPullRequestReviewComment, true},
		{"PullRequest", HookEventPullRequest, false},
		{"PullRequestAssign", HookEventPullRequestAssign, false},
		{"PullRequestComment", HookEventPullRequestComment, false},
		{"Push", HookEventPush, false},
		{"Issues", HookEventIssues, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.event.IsPullRequestReview())
		})
	}
}