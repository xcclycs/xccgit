// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package migration

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrNotSupported(t *testing.T) {
	tests := []struct {
		name   string
		entity string
		want   string
	}{
		{
			name:   "with entity",
			entity: "milestones",
			want:   "'milestones' not supported",
		},
		{
			name:   "without entity",
			entity: "",
			want:   "not supported",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ErrNotSupported{Entity: tt.entity}
			assert.Equal(t, tt.want, err.Error())
		})
	}
}

func TestIsErrNotSupported(t *testing.T) {
	t.Run("ErrNotSupported is recognized", func(t *testing.T) {
		err := ErrNotSupported{Entity: "reviews"}
		assert.True(t, IsErrNotSupported(err))
	})

	t.Run("other error is not recognized", func(t *testing.T) {
		err := errors.New("something else")
		assert.False(t, IsErrNotSupported(err))
	})

	t.Run("nil is not recognized", func(t *testing.T) {
		assert.False(t, IsErrNotSupported(nil))
	})

	t.Run("wrapped ErrNotSupported is not recognized by type assertion", func(t *testing.T) {
		err := ErrNotSupported{Entity: "labels"}
		wrapped := errors.New("wrapper: " + err.Error())
		assert.False(t, IsErrNotSupported(wrapped))
	})
}
