// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package db

import (
	"errors"
	"testing"

	"gitea.dev/modules/util"

	"github.com/stretchr/testify/assert"
)

func TestErrNotExist(t *testing.T) {
	t.Run("with resource and id", func(t *testing.T) {
		err := ErrNotExist{Resource: "User", ID: 42}
		assert.Equal(t, "User does not exist [id: 42]", err.Error())
		assert.True(t, IsErrNotExist(err))
		assert.True(t, errors.Is(err, util.ErrNotExist))
	})

	t.Run("with resource only", func(t *testing.T) {
		err := ErrNotExist{Resource: "User"}
		assert.Equal(t, "User does not exist", err.Error())
		assert.True(t, IsErrNotExist(err))
	})

	t.Run("with id only uses default resource name", func(t *testing.T) {
		err := ErrNotExist{ID: 99}
		assert.Equal(t, "record does not exist [id: 99]", err.Error())
		assert.True(t, IsErrNotExist(err))
	})

	t.Run("empty uses defaults", func(t *testing.T) {
		err := ErrNotExist{}
		assert.Equal(t, "record does not exist", err.Error())
		assert.True(t, IsErrNotExist(err))
	})

	t.Run("unwraps correctly", func(t *testing.T) {
		err := ErrNotExist{Resource: "Repo", ID: 7}
		assert.True(t, errors.Is(err, util.ErrNotExist))
		assert.False(t, errors.Is(err, util.ErrInvalidArgument))
	})
}

func TestIsErrNotExist(t *testing.T) {
	assert.True(t, IsErrNotExist(ErrNotExist{}))
	assert.False(t, IsErrNotExist(errors.New("other")))
	assert.False(t, IsErrNotExist(nil))
}

func TestErrCancelled(t *testing.T) {
	err := ErrCancelled{Message: "timeout"}
	assert.Equal(t, "Cancelled: timeout", err.Error())
	assert.True(t, IsErrCancelled(err))

	empty := ErrCancelled{}
	assert.Equal(t, "Cancelled: ", empty.Error())
	assert.True(t, IsErrCancelled(empty))
}

func TestErrCancelledf(t *testing.T) {
	err := ErrCancelledf("operation %s failed", "sync")
	assert.Equal(t, "Cancelled: operation sync failed", err.Error())
	assert.True(t, IsErrCancelled(err))
}

func TestIsErrCancelled(t *testing.T) {
	assert.True(t, IsErrCancelled(ErrCancelled{}))
	assert.False(t, IsErrCancelled(errors.New("other")))
	assert.False(t, IsErrCancelled(nil))
}

func TestErrSSHDisabled(t *testing.T) {
	err := ErrSSHDisabled{}
	assert.Equal(t, "SSH is disabled", err.Error())
	assert.True(t, IsErrSSHDisabled(err))
}

func TestIsErrSSHDisabled(t *testing.T) {
	assert.True(t, IsErrSSHDisabled(ErrSSHDisabled{}))
	assert.False(t, IsErrSSHDisabled(errors.New("other")))
	assert.False(t, IsErrSSHDisabled(nil))
}
