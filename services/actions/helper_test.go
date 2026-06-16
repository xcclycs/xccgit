// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"testing"

	actions_model "gitea.dev/models/actions"
	"gitea.dev/models/db"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/json"
	api "gitea.dev/modules/structs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetWorkflowDispatchInputsFromRun(t *testing.T) {
	t.Run("non-dispatch event returns empty", func(t *testing.T) {
		run := &actions_model.ActionRun{Event: "push", EventPayload: `{"ref":"main"}`}
		inputs, err := getWorkflowDispatchInputsFromRun(run)
		assert.NoError(t, err)
		assert.Empty(t, inputs)
	})

	t.Run("dispatch event with inputs", func(t *testing.T) {
		payload, _ := json.Marshal(api.WorkflowDispatchPayload{
			Inputs: map[string]any{"env": "prod", "debug": true},
		})
		run := &actions_model.ActionRun{Event: "workflow_dispatch", EventPayload: string(payload)}
		inputs, err := getWorkflowDispatchInputsFromRun(run)
		assert.NoError(t, err)
		assert.Equal(t, "prod", inputs["env"])
		assert.Equal(t, true, inputs["debug"])
	})

	t.Run("dispatch event with empty inputs", func(t *testing.T) {
		payload, _ := json.Marshal(api.WorkflowDispatchPayload{})
		run := &actions_model.ActionRun{Event: "workflow_dispatch", EventPayload: string(payload)}
		inputs, err := getWorkflowDispatchInputsFromRun(run)
		assert.NoError(t, err)
		assert.Empty(t, inputs)
	})

	t.Run("invalid payload returns error", func(t *testing.T) {
		run := &actions_model.ActionRun{Event: "workflow_dispatch", EventPayload: "not valid json"}
		_, err := getWorkflowDispatchInputsFromRun(run)
		assert.Error(t, err)
	})
}

func TestGetInputsForJob(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("top-level job returns dispatch inputs", func(t *testing.T) {
		payload, _ := json.Marshal(api.WorkflowDispatchPayload{
			Inputs: map[string]any{"arg1": "value1"},
		})
		run := &actions_model.ActionRun{
			ID:           9999,
			RepoID:       4,
			OwnerID:      1,
			Event:        "workflow_dispatch",
			EventPayload: string(payload),
		}
		require.NoError(t, db.Insert(ctx, run))

		job := &actions_model.ActionRunJob{
			RunID:     run.ID,
			RepoID:    run.RepoID,
			JobID:     "top-job",
			ParentJobID: 0,
		}

		inputs, err := getInputsForJob(ctx, run, job)
		assert.NoError(t, err)
		assert.Equal(t, "value1", inputs["arg1"])
	})

	t.Run("child job returns parent's CallPayload inputs", func(t *testing.T) {
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 791})

		callerPayload, _ := json.Marshal(api.WorkflowCallPayload{
			Inputs: map[string]any{"child-arg": "child-value"},
		})
		caller := &actions_model.ActionRunJob{
			RunID:       run.ID,
			RepoID:      run.RepoID,
			JobID:       "caller",
			CallPayload: string(callerPayload),
		}
		require.NoError(t, db.Insert(ctx, caller))

		child := &actions_model.ActionRunJob{
			RunID:      run.ID,
			RepoID:     run.RepoID,
			JobID:      "child",
			ParentJobID: caller.ID,
		}

		inputs, err := getInputsForJob(ctx, run, child)
		assert.NoError(t, err)
		assert.Equal(t, "child-value", inputs["child-arg"])
	})

	t.Run("child job with empty CallPayload returns empty", func(t *testing.T) {
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: 791})

		caller := &actions_model.ActionRunJob{
			RunID:       run.ID,
			RepoID:      run.RepoID,
			JobID:       "caller-empty",
			CallPayload: "",
		}
		require.NoError(t, db.Insert(ctx, caller))

		child := &actions_model.ActionRunJob{
			RunID:      run.ID,
			RepoID:     run.RepoID,
			JobID:      "child-empty",
			ParentJobID: caller.ID,
		}

		inputs, err := getInputsForJob(ctx, run, child)
		assert.NoError(t, err)
		assert.Empty(t, inputs)
	})
}

func TestEvaluateJobIf(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("empty if evaluates to allNeedsSucceed", func(t *testing.T) {
		job := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunJob{ID: 10})
		run := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRun{ID: job.RunID})
		attempt := &actions_model.ActionRunAttempt{RepoID: run.RepoID, RunID: run.ID, Attempt: 1}

		result, err := evaluateJobIf(ctx, run, attempt, job, nil, true)
		assert.NoError(t, err)
		assert.True(t, result)

		result, err = evaluateJobIf(ctx, run, attempt, job, nil, false)
		assert.NoError(t, err)
		assert.False(t, result)
	})
}

func TestFindJobNeedsAndFillJobResults(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("job with no needs returns empty results", func(t *testing.T) {
		job := &actions_model.ActionRunJob{
			ID:    999,
			JobID: "no-needs",
			Needs: []string{},
		}

		results, err := findJobNeedsAndFillJobResults(ctx, job)
		assert.NoError(t, err)
		assert.Contains(t, results, "no-needs")
	})

	t.Run("job with needs returns job results", func(t *testing.T) {
		task := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionTask{ID: 51})
		job := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionRunJob{ID: task.JobID})

		results, err := findJobNeedsAndFillJobResults(ctx, job)
		assert.NoError(t, err)
		assert.Contains(t, results, job.JobID)
	})
}