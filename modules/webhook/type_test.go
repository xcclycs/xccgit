// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package webhook

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllEvents_Completeness(t *testing.T) {
	events := AllEvents()
	assert.NotEmpty(t, events)

	// AllEvents must not include the group-only events
	for _, e := range events {
		assert.NotEqual(t, HookEventPullRequestReview, e, "AllEvents should not contain the grouped 'pull_request_review' event")
		assert.NotEqual(t, HookEventSchedule, e, "AllEvents should not contain 'schedule' (actions-only) event")
	}

	// HookEventSchedule and HookEventPullRequestReview are NOT in AllEvents, verify they still exist as constants
	_ = HookEventSchedule
	_ = HookEventPullRequestReview

	// All events in the list must have distinct values (no duplicates)
	seen := make(map[HookEventType]struct{}, len(events))
	for _, e := range events {
		_, dup := seen[e]
		assert.False(t, dup, "duplicate event in AllEvents: %s", e)
		seen[e] = struct{}{}
	}
}

func TestHookEventType_Event_IssuesGroup(t *testing.T) {
	cases := []struct {
		input HookEventType
		want  string
	}{
		{HookEventIssues, "issues"},
		{HookEventIssueAssign, "issues"},
		{HookEventIssueLabel, "issues"},
		{HookEventIssueMilestone, "issues"},
	}
	for _, c := range cases {
		t.Run(string(c.input), func(t *testing.T) {
			assert.Equal(t, c.want, c.input.Event())
		})
	}
}

func TestHookEventType_Event_PullRequestGroup(t *testing.T) {
	cases := []struct {
		input HookEventType
		want  string
	}{
		{HookEventPullRequest, "pull_request"},
		{HookEventPullRequestAssign, "pull_request"},
		{HookEventPullRequestLabel, "pull_request"},
		{HookEventPullRequestMilestone, "pull_request"},
		{HookEventPullRequestSync, "pull_request"},
		{HookEventPullRequestReviewRequest, "pull_request"},
	}
	for _, c := range cases {
		t.Run(string(c.input), func(t *testing.T) {
			assert.Equal(t, c.want, c.input.Event())
		})
	}
}

func TestHookEventType_Event_CommentGroup(t *testing.T) {
	cases := []struct {
		input HookEventType
		want  string
	}{
		{HookEventIssueComment, "issue_comment"},
		{HookEventPullRequestComment, "issue_comment"},
	}
	for _, c := range cases {
		t.Run(string(c.input), func(t *testing.T) {
			assert.Equal(t, c.want, c.input.Event())
		})
	}
}

func TestHookEventType_Event_ReviewGroup(t *testing.T) {
	cases := []struct {
		input HookEventType
		want  string
	}{
		{HookEventPullRequestReviewApproved, "pull_request_approved"},
		{HookEventPullRequestReviewRejected, "pull_request_rejected"},
		{HookEventPullRequestReviewComment, "pull_request_comment"},
	}
	for _, c := range cases {
		t.Run(string(c.input), func(t *testing.T) {
			assert.Equal(t, c.want, c.input.Event())
		})
	}
}

func TestHookEventType_Event_DefaultPassthrough(t *testing.T) {
	cases := []HookEventType{
		HookEventCreate,
		HookEventDelete,
		HookEventFork,
		HookEventPush,
		HookEventWiki,
		HookEventRepository,
		HookEventRelease,
		HookEventPackage,
		HookEventStatus,
		HookEventWorkflowRun,
		HookEventWorkflowJob,
	}
	for _, c := range cases {
		t.Run(string(c), func(t *testing.T) {
			assert.Equal(t, string(c), c.Event())
		})
	}
}

func TestHookEventType_IsPullRequest(t *testing.T) {
	prEvents := []HookEventType{
		HookEventPullRequest,
		HookEventPullRequestAssign,
		HookEventPullRequestLabel,
		HookEventPullRequestMilestone,
		HookEventPullRequestSync,
		HookEventPullRequestReviewRequest,
	}
	for _, e := range prEvents {
		assert.True(t, e.IsPullRequest(), "%s should be a pull request event", e)
	}

	nonPrEvents := []HookEventType{
		HookEventIssues,
		HookEventPush,
		HookEventPullRequestReviewApproved,
		HookEventPullRequestReviewRejected,
		HookEventPullRequestReviewComment,
	}
	for _, e := range nonPrEvents {
		assert.False(t, e.IsPullRequest(), "%s should NOT be a pull request event", e)
	}
}

func TestHookEventType_IsPullRequestReview(t *testing.T) {
	reviewEvents := []HookEventType{
		HookEventPullRequestReviewApproved,
		HookEventPullRequestReviewRejected,
		HookEventPullRequestReviewComment,
	}
	for _, e := range reviewEvents {
		assert.True(t, e.IsPullRequestReview(), "%s should be a pull request review event", e)
	}

	nonReviewEvents := []HookEventType{
		HookEventPullRequest,
		HookEventPullRequestAssign,
		HookEventPullRequest,
		HookEventPush,
		HookEventIssues,
	}
	for _, e := range nonReviewEvents {
		assert.False(t, e.IsPullRequestReview(), "%s should NOT be a pull request review event", e)
	}
}

func TestHookEventType_ClassificationMutuallyExclusive(t *testing.T) {
	// An event that is a pull_request review must NOT also be a plain pull_request event
	for _, e := range AllEvents() {
		if e.IsPullRequestReview() {
			assert.False(t, e.IsPullRequest(),
				"%s is a review event but also classified as plain pull_request", e)
		}
	}
}

func TestHookTypeConstants(t *testing.T) {
	// Ensure the string values stay stable across refactors
	assert.Equal(t, "gitea", GITEA)
	assert.Equal(t, "gogs", GOGS)
	assert.Equal(t, "slack", SLACK)
	assert.Equal(t, "discord", DISCORD)
	assert.Equal(t, "dingtalk", DINGTALK)
	assert.Equal(t, "telegram", TELEGRAM)
	assert.Equal(t, "msteams", MSTEAMS)
	assert.Equal(t, "feishu", FEISHU)
	assert.Equal(t, "matrix", MATRIX)
	assert.Equal(t, "wechatwork", WECHATWORK)
	assert.Equal(t, "packagist", PACKAGIST)
}

func TestHookStatusValues(t *testing.T) {
	assert.Equal(t, HookStatus(0), HookStatusNone)
	assert.Equal(t, HookStatus(1), HookStatusSucceed)
	assert.Equal(t, HookStatus(2), HookStatusFail)
}
