// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"testing"
	"time"

	"gitea.dev/models/db"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/timeutil"
	webhook_module "gitea.dev/modules/webhook"

	"github.com/stretchr/testify/assert"
)

func TestUpdateRepoRunsNumbers(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// update the number to a wrong one, the original is 3
	_, err := db.GetEngine(t.Context()).ID(4).Cols("num_closed_action_runs").Update(&repo_model.Repository{
		NumClosedActionRuns: 2,
	})
	assert.NoError(t, err)

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 4})
	assert.Equal(t, 4, repo.NumActionRuns)
	assert.Equal(t, 2, repo.NumClosedActionRuns)

	// now update will correct them, only num_actionr_runs and num_closed_action_runs should be updated
	UpdateRepoRunsNumbers(t.Context(), repo.ID)
	repo = unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 4})
	assert.Equal(t, 4, repo.NumActionRuns)
	assert.Equal(t, 3, repo.NumClosedActionRuns)
}

func TestActionRun_Duration_NonNegative(t *testing.T) {
	run := &ActionRun{
		Started:          timeutil.TimeStamp(100),
		Stopped:          timeutil.TimeStamp(200),
		Status:           StatusSuccess,
		PreviousDuration: -time.Hour,
	}
	assert.Equal(t, time.Duration(0), run.Duration())
}

func TestActionRun_PrettyRef(t *testing.T) {
	tests := []struct {
		name     string
		ref      string
		expected string
	}{
		{
			name:     "pull request ref",
			ref:      "refs/pull/123/head",
			expected: "#123",
		},
		{
			name:     "branch ref",
			ref:      "refs/heads/main",
			expected: "main",
		},
		{
			name:     "tag ref",
			ref:      "refs/tags/v1.0.0",
			expected: "v1.0.0",
		},
		{
			name:     "simple branch name",
			ref:      "feature-branch",
			expected: "feature-branch",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := &ActionRun{Ref: tt.ref}
			assert.Equal(t, tt.expected, run.PrettyRef())
		})
	}
}

func TestActionRun_IsSchedule(t *testing.T) {
	tests := []struct {
		name       string
		scheduleID int64
		expected   bool
	}{
		{
			name:       "scheduled run",
			scheduleID: 123,
			expected:   true,
		},
		{
			name:       "non-scheduled run",
			scheduleID: 0,
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := &ActionRun{ScheduleID: tt.scheduleID}
			assert.Equal(t, tt.expected, run.IsSchedule())
		})
	}
}

func TestActionRun_GetPushEventPayload_InvalidEvent(t *testing.T) {
	run := &ActionRun{
		Event:        webhook_module.HookEventIssues,
		EventPayload: `{"ref": "refs/heads/main"}`,
	}

	payload, err := run.GetPushEventPayload()
	assert.Error(t, err)
	assert.Nil(t, payload)
	assert.Contains(t, err.Error(), "is not a push event")
}

func TestActionRun_GetPullRequestEventPayload_InvalidEvent(t *testing.T) {
	run := &ActionRun{
		Event:        webhook_module.HookEventPush,
		EventPayload: `{"ref": "refs/heads/main"}`,
	}

	payload, err := run.GetPullRequestEventPayload()
	assert.Error(t, err)
	assert.Nil(t, payload)
	assert.Contains(t, err.Error(), "is not a pull request event")
}

func TestActionRun_GetWorkflowRunEventPayload_InvalidEvent(t *testing.T) {
	run := &ActionRun{
		Event:        webhook_module.HookEventPush,
		EventPayload: `{"action": "completed"}`,
	}

	payload, err := run.GetWorkflowRunEventPayload()
	assert.Error(t, err)
	assert.Nil(t, payload)
	assert.Contains(t, err.Error(), "is not a workflow run event")
}

func TestActionRun_GetPushEventPayload_InvalidJSON(t *testing.T) {
	run := &ActionRun{
		Event:        webhook_module.HookEventPush,
		EventPayload: `invalid json`,
	}

	payload, err := run.GetPushEventPayload()
	assert.Error(t, err)
	assert.Nil(t, payload)
}

func TestActionRun_GetPullRequestEventPayload_InvalidJSON(t *testing.T) {
	run := &ActionRun{
		Event:        webhook_module.HookEventPullRequest,
		EventPayload: `invalid json`,
	}

	payload, err := run.GetPullRequestEventPayload()
	assert.Error(t, err)
	assert.Nil(t, payload)
}

func TestActionRun_Duration_Calculation(t *testing.T) {
	tests := []struct {
		name             string
		started          timeutil.TimeStamp
		stopped          timeutil.TimeStamp
		status           Status
		previousDuration time.Duration
		expected         time.Duration
	}{
		{
			name:             "normal duration",
			started:          timeutil.TimeStamp(100),
			stopped:          timeutil.TimeStamp(200),
			status:           StatusSuccess,
			previousDuration: 0,
			expected:         100 * time.Second,
		},
		{
			name:             "with previous duration",
			started:          timeutil.TimeStamp(100),
			stopped:          timeutil.TimeStamp(200),
			status:           StatusSuccess,
			previousDuration: 50 * time.Second,
			expected:         150 * time.Second,
		},
		{
			name:             "negative result returns zero",
			started:          timeutil.TimeStamp(100),
			stopped:          timeutil.TimeStamp(50),
			status:           StatusSuccess,
			previousDuration: 0,
			expected:         0,
		},
		{
			name:             "running status uses updated timestamp",
			started:          timeutil.TimeStamp(100),
			stopped:          0,
			status:           StatusRunning,
			previousDuration: 0,
			expected:         0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := &ActionRun{
				Started:          tt.started,
				Stopped:          tt.stopped,
				Status:           tt.status,
				PreviousDuration: tt.previousDuration,
			}
			assert.Equal(t, tt.expected, run.Duration())
		})
	}
}
