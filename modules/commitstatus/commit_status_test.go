// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package commitstatus

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsMethods(t *testing.T) {
	tests := []struct {
		state   CommitStatusState
		pending bool
		success bool
		err     bool
		failure bool
		warning bool
		skipped bool
	}{
		{CommitStatusPending, true, false, false, false, false, false},
		{CommitStatusSuccess, false, true, false, false, false, false},
		{CommitStatusError, false, false, true, false, false, false},
		{CommitStatusFailure, false, false, false, true, false, false},
		{CommitStatusWarning, false, false, false, false, true, false},
		{CommitStatusSkipped, false, false, false, false, false, true},
		{CommitStatusState("unknown"), false, false, false, false, false, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.state), func(t *testing.T) {
			assert.Equal(t, tt.pending, tt.state.IsPending())
			assert.Equal(t, tt.success, tt.state.IsSuccess())
			assert.Equal(t, tt.err, tt.state.IsError())
			assert.Equal(t, tt.failure, tt.state.IsFailure())
			assert.Equal(t, tt.warning, tt.state.IsWarning())
			assert.Equal(t, tt.skipped, tt.state.IsSkipped())
		})
	}
}

func TestCommitStatusStateString(t *testing.T) {
	assert.Equal(t, "pending", CommitStatusPending.String())
	assert.Equal(t, "success", CommitStatusSuccess.String())
	assert.Equal(t, "error", CommitStatusError.String())
	assert.Equal(t, "failure", CommitStatusFailure.String())
	assert.Equal(t, "warning", CommitStatusWarning.String())
	assert.Equal(t, "skipped", CommitStatusSkipped.String())
}

func TestCombineWithSkipped(t *testing.T) {
	tests := []struct {
		name     string
		states   CommitStatusStates
		expected CommitStatusState
	}{
		{
			name:     "success and skipped",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusSkipped},
			expected: CommitStatusSuccess,
		},
		{
			name:     "skipped and pending",
			states:   CommitStatusStates{CommitStatusSkipped, CommitStatusPending},
			expected: CommitStatusPending,
		},
		{
			name:     "skipped and error",
			states:   CommitStatusStates{CommitStatusSkipped, CommitStatusError},
			expected: CommitStatusFailure,
		},
		{
			name:     "skipped and failure",
			states:   CommitStatusStates{CommitStatusSkipped, CommitStatusFailure},
			expected: CommitStatusFailure,
		},
		{
			name:     "skipped and warning",
			states:   CommitStatusStates{CommitStatusSkipped, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "all success and skipped mixed",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusSkipped, CommitStatusSuccess},
			expected: CommitStatusSuccess,
		},
		{
			name:     "skipped only",
			states:   CommitStatusStates{CommitStatusSkipped},
			expected: CommitStatusSuccess,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.states.Combine())
		})
	}
}

func TestCombine(t *testing.T) {
	tests := []struct {
		name     string
		states   CommitStatusStates
		expected CommitStatusState
	}{
		// 0 states
		{
			name:     "empty",
			states:   CommitStatusStates{},
			expected: CommitStatusPending,
		},
		// 1 state
		{
			name:     "pending",
			states:   CommitStatusStates{CommitStatusPending},
			expected: CommitStatusPending,
		},
		{
			name:     "success",
			states:   CommitStatusStates{CommitStatusSuccess},
			expected: CommitStatusSuccess,
		},
		{
			name:     "error",
			states:   CommitStatusStates{CommitStatusError},
			expected: CommitStatusFailure,
		},
		{
			name:     "failure",
			states:   CommitStatusStates{CommitStatusFailure},
			expected: CommitStatusFailure,
		},
		{
			name:     "warning",
			states:   CommitStatusStates{CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		// 2 states
		{
			name:     "pending and success",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusSuccess},
			expected: CommitStatusPending,
		},
		{
			name:     "pending and error",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusError},
			expected: CommitStatusFailure,
		},
		{
			name:     "pending and failure",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusFailure},
			expected: CommitStatusFailure,
		},
		{
			name:     "pending and warning",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "success and error",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusError},
			expected: CommitStatusFailure,
		},
		{
			name:     "success and failure",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusFailure},
			expected: CommitStatusFailure,
		},
		{
			name:     "success and warning",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "error and failure",
			states:   CommitStatusStates{CommitStatusError, CommitStatusFailure},
			expected: CommitStatusFailure,
		},
		{
			name:     "error and warning",
			states:   CommitStatusStates{CommitStatusError, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "failure and warning",
			states:   CommitStatusStates{CommitStatusFailure, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		// 3 states
		{
			name:     "pending, success and warning",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusSuccess, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "pending, success and error",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusSuccess, CommitStatusError},
			expected: CommitStatusFailure,
		},
		{
			name:     "pending, success and failure",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusSuccess, CommitStatusFailure},
			expected: CommitStatusFailure,
		},
		{
			name:     "pending, error and failure",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusError, CommitStatusFailure},
			expected: CommitStatusFailure,
		},
		{
			name:     "success, error and warning",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusError, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "success, failure and warning",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusFailure, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "error, failure and warning",
			states:   CommitStatusStates{CommitStatusError, CommitStatusFailure, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "success, warning and skipped",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusWarning, CommitStatusSkipped},
			expected: CommitStatusFailure,
		},
		// All success
		{
			name:     "all success",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusSuccess, CommitStatusSuccess},
			expected: CommitStatusSuccess,
		},
		// All pending
		{
			name:     "all pending",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusPending, CommitStatusPending},
			expected: CommitStatusPending,
		},
		{
			name:     "all skipped",
			states:   CommitStatusStates{CommitStatusSkipped, CommitStatusSkipped, CommitStatusSkipped},
			expected: CommitStatusSuccess,
		},
		// 4 states
		{
			name:     "pending, success, error and warning",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusSuccess, CommitStatusError, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "pending, success, failure and warning",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusSuccess, CommitStatusFailure, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "pending, error, failure and warning",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusError, CommitStatusFailure, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "success, error, failure and warning",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusError, CommitStatusFailure, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "mixed states",
			states:   CommitStatusStates{CommitStatusPending, CommitStatusSuccess, CommitStatusError, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "mixed states with all success",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusSuccess, CommitStatusPending, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
		{
			name:     "all success with warning",
			states:   CommitStatusStates{CommitStatusSuccess, CommitStatusSuccess, CommitStatusSuccess, CommitStatusWarning},
			expected: CommitStatusFailure,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.states.Combine()
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
