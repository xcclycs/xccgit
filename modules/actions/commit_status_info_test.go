// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"testing"

	actions_model "gitea.dev/models/actions"
	git_model "gitea.dev/models/git"

	"github.com/stretchr/testify/assert"
)

func TestCommitActionsStatusMap_IconStatus(t *testing.T) {
	tests := []struct {
		name     string
		statusID int64
		expected string
	}{
		{
			name:     "status found",
			statusID: 123,
			expected: "success",
		},
		{
			name:     "status not found",
			statusID: 456,
			expected: "",
		},
	}

	m := CommitActionsStatusMap{
		123: actions_model.StatusSuccess,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := m.IconStatus(&git_model.CommitStatus{ID: tt.statusID})
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetCommitActionsStatusMap_EmptyStatuses(t *testing.T) {
	ctx := t.Context()

	result := GetCommitActionsStatusMap(ctx, nil)
	assert.Nil(t, result)

	result = GetCommitActionsStatusMap(ctx, []*git_model.CommitStatus{})
	assert.Nil(t, result)
}

func TestGetCommitActionsStatusMap_NilStatus(t *testing.T) {
	ctx := t.Context()

	statuses := []*git_model.CommitStatus{nil}
	result := GetCommitActionsStatusMap(ctx, statuses)
	assert.Nil(t, result)
}

