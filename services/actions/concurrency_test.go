// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"testing"

	actions_model "gitea.dev/models/actions"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/json"
	api "gitea.dev/modules/structs"

	act_model "gitea.com/gitea/runner/act/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEvaluateRunConcurrencyFillModel(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 791})

	t.Run("basic concurrency group evaluation", func(t *testing.T) {
		attempt := &actions_model.ActionRunAttempt{RepoID: run.RepoID, RunID: run.ID, Attempt: 1}

		expr := &act_model.RawConcurrency{
			Group:            "test-group-${{ github.run_id }}",
			CancelInProgress: "true",
		}

		assert.NoError(t, EvaluateRunConcurrencyFillModel(ctx, run, attempt, expr, nil, nil))
		assert.Contains(t, attempt.ConcurrencyGroup, "test-group-791")
		assert.True(t, attempt.ConcurrencyCancel)
	})

	t.Run("cancel in progress disabled", func(t *testing.T) {
		attempt := &actions_model.ActionRunAttempt{RepoID: run.RepoID, RunID: run.ID, Attempt: 1}

		expr := &act_model.RawConcurrency{
			Group:            "test-group",
			CancelInProgress: "false",
		}

		assert.NoError(t, EvaluateRunConcurrencyFillModel(ctx, run, attempt, expr, nil, nil))
		assert.Equal(t, "test-group", attempt.ConcurrencyGroup)
		assert.False(t, attempt.ConcurrencyCancel)
	})

	t.Run("workflow dispatch inputs in concurrency", func(t *testing.T) {
		payload, _ := json.Marshal(api.WorkflowDispatchPayload{
			Inputs: map[string]any{"env": "production"},
		})
		runWithInputs := &actions_model.ActionRun{
			RepoID:        run.RepoID,
			OwnerID:       run.OwnerID,
			WorkflowID:    "dispatch.yaml",
			TriggerUserID: 1,
			Ref:           "refs/heads/master",
			CommitSHA:     "c2d72f548424103f01ee1dc02889c1e2bff816b0",
			Event:         "workflow_dispatch",
			TriggerEvent:  "workflow_dispatch",
			EventPayload:  string(payload),
		}
		require.NoError(t, runWithInputs.LoadAttributes(ctx))

		attempt := &actions_model.ActionRunAttempt{RepoID: runWithInputs.RepoID, RunID: runWithInputs.ID, Attempt: 1}

		expr := &act_model.RawConcurrency{
			Group:            "group-${{ inputs.env }}",
			CancelInProgress: "true",
		}

		assert.NoError(t, EvaluateRunConcurrencyFillModel(ctx, runWithInputs, attempt, expr, nil, nil))
		assert.Contains(t, attempt.ConcurrencyGroup, "group-production")
	})
}

func TestEvaluateJobConcurrencyFillModel(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("basic job concurrency evaluation", func(t *testing.T) {
		job := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunJob{ID: 771})
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: job.RunID})
		attempt := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunAttempt{RunID: run.ID})

		rawConcurrency := `group: job-group-${{ github.job }}
cancel-in-progress: true`
		job.RawConcurrency = rawConcurrency

		assert.NoError(t, EvaluateJobConcurrencyFillModel(ctx, run, attempt, job, nil, nil))
		assert.Contains(t, job.ConcurrencyGroup, "job-group-")
		assert.True(t, job.ConcurrencyCancel)
		assert.True(t, job.IsConcurrencyEvaluated)
	})

	t.Run("concurrency with needs dependency", func(t *testing.T) {
		job := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunJob{ID: 772})
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: job.RunID})
		attempt := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunAttempt{RunID: run.ID})

		rawConcurrency := `group: dependent-group-${{ needs.previous.outputs.value }}
cancel-in-progress: false`
		job.RawConcurrency = rawConcurrency
		job.Needs = []string{"previous"}

		err := EvaluateJobConcurrencyFillModel(ctx, run, attempt, job, nil, nil)
		assert.NoError(t, err)
		assert.False(t, job.ConcurrencyCancel)
	})
}