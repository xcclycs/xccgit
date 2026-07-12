// Copyright 2017 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issue

import (
	"testing"

	issues_model "gitea.dev/models/issues"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"

	"github.com/stretchr/testify/assert"
)

func TestIssue_AddLabels(t *testing.T) {
	tests := []struct {
		issueID  int64
		labelIDs []int64
		doerID   int64
	}{
		{1, []int64{1, 2}, 2}, // non-pull-request
		{1, []int64{}, 2},     // non-pull-request, empty
		{2, []int64{1, 2}, 2}, // pull-request
		{2, []int64{}, 1},     // pull-request, empty
	}
	for _, test := range tests {
		assert.NoError(t, unittest.PrepareTestDatabase())
		issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: test.issueID})
		labels := make([]*issues_model.Label, len(test.labelIDs))
		for i, labelID := range test.labelIDs {
			labels[i] = unittest.AssertExistsAndLoadBean(t, &issues_model.Label{ID: labelID})
		}
		doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: test.doerID})
		assert.NoError(t, AddLabels(t.Context(), issue, doer, labels))
		for _, labelID := range test.labelIDs {
			unittest.AssertExistsAndLoadBean(t, &issues_model.IssueLabel{IssueID: test.issueID, LabelID: labelID})
		}
	}
}

func TestIssue_AddLabel(t *testing.T) {
	tests := []struct {
		issueID int64
		labelID int64
		doerID  int64
	}{
		{1, 2, 2}, // non-pull-request, not-already-added label
		{1, 1, 2}, // non-pull-request, already-added label
		{2, 2, 2}, // pull-request, not-already-added label
		{2, 1, 2}, // pull-request, already-added label
	}
	for _, test := range tests {
		assert.NoError(t, unittest.PrepareTestDatabase())
		issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: test.issueID})
		label := unittest.AssertExistsAndLoadBean(t, &issues_model.Label{ID: test.labelID})
		doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: test.doerID})
		assert.NoError(t, AddLabel(t.Context(), issue, doer, label))
		unittest.AssertExistsAndLoadBean(t, &issues_model.IssueLabel{IssueID: test.issueID, LabelID: test.labelID})
	}
}

func TestIssue_RemoveLabelPermissionValidation(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Test removing label with insufficient permissions
	// User 5 doesn't have write access to repo 1
	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 1})
	label := unittest.AssertExistsAndLoadBean(t, &issues_model.Label{ID: 1})
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 5}) // User without write permission

	err := RemoveLabel(t.Context(), issue, doer, label)
	assert.Error(t, err)
	// Should return permission error (ErrRepoLabelNotExist or ErrOrgLabelNotExist)
	assert.True(t, issues_model.IsErrRepoLabelNotExist(err) || issues_model.IsErrOrgLabelNotExist(err))

	// Verify label still exists on issue after failed removal
	unittest.AssertExistsAndLoadBean(t, &issues_model.IssueLabel{IssueID: issue.ID, LabelID: label.ID})
}

func TestIssue_RemoveLabelSuccess(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	// Test successful label removal with proper permissions
	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 1})
	label := unittest.AssertExistsAndLoadBean(t, &issues_model.Label{ID: 1})
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2}) // User with write permission

	// Verify label exists before removal
	unittest.AssertExistsAndLoadBean(t, &issues_model.IssueLabel{IssueID: issue.ID, LabelID: label.ID})

	err := RemoveLabel(t.Context(), issue, doer, label)
	assert.NoError(t, err)

	// Verify label is removed
	unittest.AssertNotExistsBean(t, &issues_model.IssueLabel{IssueID: issue.ID, LabelID: label.ID})
}

func TestIssue_ReplaceLabels(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 1})
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	// Get current labels
	oldLabels, err := issues_model.GetLabelsByIssueID(t.Context(), issue.ID)
	assert.NoError(t, err)
	assert.Greater(t, len(oldLabels), 0)

	// Replace with new labels
	newLabels := []*issues_model.Label{
		unittest.AssertExistsAndLoadBean(t, &issues_model.Label{ID: 2}),
	}

	err = ReplaceLabels(t.Context(), issue, doer, newLabels)
	assert.NoError(t, err)

	// Verify old labels are removed and new ones added
	currentLabels, err := issues_model.GetLabelsByIssueID(t.Context(), issue.ID)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(currentLabels))
	assert.Equal(t, newLabels[0].ID, currentLabels[0].ID)
}

func TestIssue_ClearLabels(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	issue := unittest.AssertExistsAndLoadBean(t, &issues_model.Issue{ID: 1})
	doer := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 2})

	// Verify issue has labels before clearing
	labelsBefore, err := issues_model.GetLabelsByIssueID(t.Context(), issue.ID)
	assert.NoError(t, err)
	assert.Greater(t, len(labelsBefore), 0)

	err = ClearLabels(t.Context(), issue, doer)
	assert.NoError(t, err)

	// Verify all labels are cleared
	labelsAfter, err := issues_model.GetLabelsByIssueID(t.Context(), issue.ID)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(labelsAfter))
}
