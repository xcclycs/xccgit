// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"errors"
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

func TestNewInvalidArgumentErrorf(t *testing.T) {
	err := NewInvalidArgumentErrorf("bad value: %d", 42)
	assert.Equal(t, "bad value: 42", err.Error())
	assert.True(t, errors.Is(err, ErrInvalidArgument))
}

func TestNewPermissionDeniedErrorf(t *testing.T) {
	err := NewPermissionDeniedErrorf("no access to %s", "repo")
	assert.Equal(t, "no access to repo", err.Error())
	assert.True(t, errors.Is(err, ErrPermissionDenied))
}

func TestNewAlreadyExistErrorf(t *testing.T) {
	err := NewAlreadyExistErrorf("name %s exists", "foo")
	assert.Equal(t, "name foo exists", err.Error())
	assert.True(t, errors.Is(err, ErrAlreadyExist))
}

func TestNewNotExistErrorf(t *testing.T) {
	err := NewNotExistErrorf("record %d not found", 99)
	assert.Equal(t, "record 99 not found", err.Error())
	assert.True(t, errors.Is(err, ErrNotExist))
}

func TestErrorWrapWithoutFormat(t *testing.T) {
	err := ErrorWrap(io.EOF, "simple message")
	assert.Equal(t, "simple message", err.Error())
	assert.ErrorIs(t, err, io.EOF)
}
