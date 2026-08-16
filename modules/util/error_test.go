// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrorTranslatable(t *testing.T) {
	var err error

	err = ErrorWrapTranslatable(io.EOF, "key", 1)
	assert.ErrorIs(t, err, io.EOF)
	assert.Equal(t, "EOF", err.Error())
	assert.Equal(t, "key", err.(*errorTranslatableWrapper).trKey)
	assert.Equal(t, []any{1}, err.(*errorTranslatableWrapper).trArgs)

	err = ErrorWrap(err, "new msg %d", 100)
	assert.ErrorIs(t, err, io.EOF)
	assert.Equal(t, "new msg 100", err.Error())

	errTr := ErrorAsTranslatable(err)
	assert.Equal(t, "EOF", errTr.Error())
	assert.Equal(t, "key", errTr.(*errorTranslatableWrapper).trKey)
}

func TestErrorWrap(t *testing.T) {
	t.Run("no format args", func(t *testing.T) {
		err := ErrorWrap(io.EOF, "wrapped message")
		assert.ErrorIs(t, err, io.EOF)
		assert.Equal(t, "wrapped message", err.Error())
	})

	t.Run("with format args", func(t *testing.T) {
		err := ErrorWrap(io.EOF, "wrapped %d %s", 42, "items")
		assert.ErrorIs(t, err, io.EOF)
		assert.Equal(t, "wrapped 42 items", err.Error())
	})
}

func TestNamedErrorFactories(t *testing.T) {
	t.Run("NewInvalidArgumentErrorf", func(t *testing.T) {
		err := NewInvalidArgumentErrorf("bad arg %s", "x")
		assert.ErrorIs(t, err, ErrInvalidArgument)
		assert.Equal(t, "bad arg x", err.Error())
	})

	t.Run("NewPermissionDeniedErrorf", func(t *testing.T) {
		err := NewPermissionDeniedErrorf("no access to %d", 3)
		assert.ErrorIs(t, err, ErrPermissionDenied)
		assert.Equal(t, "no access to 3", err.Error())
	})

	t.Run("NewAlreadyExistErrorf", func(t *testing.T) {
		err := NewAlreadyExistErrorf("%s exists", "foo")
		assert.ErrorIs(t, err, ErrAlreadyExist)
		assert.Equal(t, "foo exists", err.Error())
	})

	t.Run("NewNotExistErrorf", func(t *testing.T) {
		err := NewNotExistErrorf("%s missing", "bar")
		assert.ErrorIs(t, err, ErrNotExist)
		assert.Equal(t, "bar missing", err.Error())
	})
}
