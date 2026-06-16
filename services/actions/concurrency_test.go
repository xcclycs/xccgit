// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"testing"

	actions_model "gitea.dev/models/actions"
	"gitea.dev/models/unittest"

	act_model "gitea.com/gitea/runner/act/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEvaluateRunConcurrencyFillModel(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("nil concurrency returns empty group", func(t *testing.T) {
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 791})
		attempt := &actions_model.ActionRunAttempt{RepoID: run.RepoID, RunID: run.ID, Attempt: 1}

		err := EvaluateRunConcurrencyFillModel(ctx, run, attempt, nil, nil, nil)
		assert.NoError(t, err)
		assert.Empty(t, attempt.ConcurrencyGroup)
		assert.False(t, attempt.ConcurrencyCancel)
	})

	t.Run("evaluates group expression with context", func(t *testing.T) {
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 791})
		attempt := &actions_model.ActionRunAttempt{RepoID: run.RepoID, RunID: run.ID, Attempt: 1}

		expr := &act_model.RawConcurrency{
			Group:            "test-group-${{ github.run_id }}",
			CancelInProgress: "true",
		}

		err := EvaluateRunConcurrencyFillModel(ctx, run, attempt, expr, nil, nil)
		assert.NoError(t, err)
		assert.Contains(t, attempt.ConcurrencyGroup, "test-group-")
		assert.Contains(t, attempt.ConcurrencyGroup, "791")
		assert.True(t, attempt.ConcurrencyCancel)
	})

	t.Run("evaluates cancel-in-progress as false", func(t *testing.T) {
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 791})
		attempt := &actions_model.ActionRunAttempt{RepoID: run.RepoID, RunID: run.ID, Attempt: 1}

		expr := &act_model.RawConcurrency{
			Group:            "my-group",
			CancelInProgress: "false",
		}

		err := EvaluateRunConcurrencyFillModel(ctx, run, attempt, expr, nil, nil)
		assert.NoError(t, err)
		assert.Equal(t, "my-group", attempt.ConcurrencyGroup)
		assert.False(t, attempt.ConcurrencyCancel)
	})

	t.Run("invalid expression returns error", func(t *testing.T) {
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 791})
		attempt := &actions_model.ActionRunAttempt{RepoID: run.RepoID, RunID: run.ID, Attempt: 1}

		expr := &act_model.RawConcurrency{
			Group: "${{ invalid syntax }}",
		}

		err := EvaluateRunConcurrencyFillModel(ctx, run, attempt, expr, nil, nil)
		assert.Error(t, err)
	})
}

func TestEvaluateJobConcurrencyFillModel(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("job with no concurrency configured", func(t *testing.T) {
		job := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunJob{ID: 10})
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: job.RunID})
		attempt := &actions_model.ActionRunAttempt{RepoID: run.RepoID, RunID: run.ID, Attempt: 1}

		job.RawConcurrency = ""
		err := EvaluateJobConcurrencyFillModel(ctx, run, attempt, job, nil, nil)
		assert.NoError(t, err)
		assert.Empty(t, job.ConcurrencyGroup)
		assert.False(t, job.ConcurrencyCancel)
		assert.False(t, job.IsConcurrencyEvaluated)
	})

	t.Run("evaluates job-level concurrency", func(t *testing.T) {
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 791})
		attempt := &actions_model.ActionRunAttempt{RepoID: run.RepoID, RunID: run.ID, Attempt: 1}

		job := &actions_model.ActionRunJob{
			RunID:    run.ID,
			Run:      run,
			RepoID:   run.RepoID,
			OwnerID:  run.OwnerID,
			CommitSHA: run.CommitSHA,
			JobID:    "test-job",
			Attempt:  1,
			RawConcurrency: `group: "job-group-${{ github.run_id }}"
cancel-in-progress: true`,
		}
		require.NoError(t, unittest.InsertBean(job))

		err := EvaluateJobConcurrencyFillModel(ctx, run, attempt, job, nil, nil)
		assert.NoError(t, err)
		assert.Contains(t, job.ConcurrencyGroup, "job-group-")
		assert.True(t, job.IsConcurrencyEvaluated)
	})
}