// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package pull_test

import (
	"testing"

	"gitea.dev/models/pull"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"

	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	unittest.MainTest(m)
}

func TestScheduleAutoMerge(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
	pr := unittest.AssertExistsAndLoadBean(t, &pull.PullRequest{ID: 2})

	err := pull.ScheduleAutoMerge(t.Context(), user, pr.ID, repo_model.MergeStyleMerge, "merge message", false)
	assert.NoError(t, err)

	exists, scheduled, err := pull.GetScheduledMergeByPullID(t.Context(), pr.ID)
	assert.NoError(t, err)
	assert.True(t, exists)
	assert.NotNil(t, scheduled)
	assert.Equal(t, pr.ID, scheduled.PullID)
	assert.Equal(t, user.ID, scheduled.DoerID)
	assert.Equal(t, repo_model.MergeStyleMerge, scheduled.MergeStyle)
	assert.Equal(t, "merge message", scheduled.Message)
	assert.False(t, scheduled.DeleteBranchAfterMerge)
}

func TestScheduleAutoMerge_DuplicateSchedule(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
	pr := unittest.AssertExistsAndLoadBean(t, &pull.PullRequest{ID: 2})

	err := pull.ScheduleAutoMerge(t.Context(), user, pr.ID, repo_model.MergeStyleMerge, "first schedule", false)
	assert.NoError(t, err)

	err = pull.ScheduleAutoMerge(t.Context(), user, pr.ID, repo_model.MergeStyleSquash, "second schedule", false)
	assert.Error(t, err)
	assert.True(t, pull.IsErrAlreadyScheduledToAutoMerge(err))

	exists, scheduled, err := pull.GetScheduledMergeByPullID(t.Context(), pr.ID)
	assert.NoError(t, err)
	assert.True(t, exists)
	assert.NotNil(t, scheduled)
	assert.Equal(t, "first schedule", scheduled.Message)
}

func TestGetScheduledMergeByPullID_NotFound(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	exists, scheduled, err := pull.GetScheduledMergeByPullID(t.Context(), 9999)
	assert.NoError(t, err)
	assert.False(t, exists)
	assert.Nil(t, scheduled)
}

func TestDeleteScheduledAutoMerge(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
	pr := unittest.AssertExistsAndLoadBean(t, &pull.PullRequest{ID: 2})

	err := pull.ScheduleAutoMerge(t.Context(), user, pr.ID, repo_model.MergeStyleMerge, "to be deleted", false)
	assert.NoError(t, err)

	err = pull.DeleteScheduledAutoMerge(t.Context(), pr.ID)
	assert.NoError(t, err)

	exists, scheduled, err := pull.GetScheduledMergeByPullID(t.Context(), pr.ID)
	assert.NoError(t, err)
	assert.False(t, exists)
	assert.Nil(t, scheduled)
}

func TestDeleteScheduledAutoMerge_NotFound(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	err := pull.DeleteScheduledAutoMerge(t.Context(), 9999)
	assert.Error(t, err)
}

func TestScheduleAutoMerge_DeleteBranchAfterMerge(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
	pr := unittest.AssertExistsAndLoadBean(t, &pull.PullRequest{ID: 2})

	err := pull.ScheduleAutoMerge(t.Context(), user, pr.ID, repo_model.MergeStyleRebase, "merge and delete", true)
	assert.NoError(t, err)

	exists, scheduled, err := pull.GetScheduledMergeByPullID(t.Context(), pr.ID)
	assert.NoError(t, err)
	assert.True(t, exists)
	assert.NotNil(t, scheduled)
	assert.True(t, scheduled.DeleteBranchAfterMerge)
}

func TestScheduleAutoMerge_MultipleStyles(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	testStyles := []repo_model.MergeStyle{
		repo_model.MergeStyleMerge,
		repo_model.MergeStyleSquash,
		repo_model.MergeStyleRebase,
		repo_model.MergeStyleRebaseMerge,
		repo_model.MergeStyleFastForwardOnly,
	}

	for i, style := range testStyles {
		pr := unittest.AssertExistsAndLoadBean(t, &pull.PullRequest{ID: int64(i + 2)})
		err := pull.ScheduleAutoMerge(t.Context(), user, pr.ID, style, string(style), false)
		assert.NoError(t, err, "Failed to schedule with style %s", style)

		exists, scheduled, err := pull.GetScheduledMergeByPullID(t.Context(), pr.ID)
		assert.NoError(t, err)
		assert.True(t, exists)
		assert.Equal(t, style, scheduled.MergeStyle)
	}
}

func TestAutoMerge_GetDoer(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})
	pr := unittest.AssertExistsAndLoadBean(t, &pull.PullRequest{ID: 2})

	err := pull.ScheduleAutoMerge(t.Context(), user, pr.ID, repo_model.MergeStyleMerge, "test message", false)
	assert.NoError(t, err)

	exists, scheduled, err := pull.GetScheduledMergeByPullID(t.Context(), pr.ID)
	assert.NoError(t, err)
	assert.True(t, exists)
	assert.NotNil(t, scheduled)
	assert.Equal(t, user.ID, scheduled.DoerID)
}
