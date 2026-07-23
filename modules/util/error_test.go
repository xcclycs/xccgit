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

func TestErrorWrap(t *testing.T) {
	tests := []struct {
		name     string
		unwrap   error
		message  string
		args     []any
		wantMsg  string
	}{
		{
			name:    "simple wrap without args",
			unwrap:  io.EOF,
			message: "operation failed",
			wantMsg: "operation failed",
		},
		{
			name:    "wrap with format args",
			unwrap:  io.ErrUnexpectedEOF,
			message: "failed to process %s: %d",
			args:    []any{"file.txt", 42},
			wantMsg: "failed to process file.txt: 42",
		},
		{
			name:    "wrap nil error",
			unwrap:  nil,
			message: "no error",
			wantMsg: "no error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ErrorWrap(tt.unwrap, tt.message, tt.args...)
			assert.Equal(t, tt.wantMsg, err.Error())
			if tt.unwrap != nil {
				assert.ErrorIs(t, err, tt.unwrap)
			}
		})
	}
}

func TestNewInvalidArgumentErrorf(t *testing.T) {
	err := NewInvalidArgumentErrorf("invalid parameter: %s", "name")
	assert.ErrorIs(t, err, ErrInvalidArgument)
	assert.Equal(t, "invalid parameter: name", err.Error())
	assert.Contains(t, err.Error(), "invalid parameter")
}

func TestNewPermissionDeniedErrorf(t *testing.T) {
	err := NewPermissionDeniedErrorf("access denied for user %s", "admin")
	assert.ErrorIs(t, err, ErrPermissionDenied)
	assert.Equal(t, "access denied for user admin", err.Error())
}

func TestNewAlreadyExistErrorf(t *testing.T) {
	err := NewAlreadyExistErrorf("resource %s already exists", "test.txt")
	assert.ErrorIs(t, err, ErrAlreadyExist)
	assert.Equal(t, "resource test.txt already exists", err.Error())
}

func TestNewNotExistErrorf(t *testing.T) {
	err := NewNotExistErrorf("resource %s not found", "test.txt")
	assert.ErrorIs(t, err, ErrNotExist)
	assert.Equal(t, "resource test.txt not found", err.Error())
}

func TestErrorWrapperUnwrap(t *testing.T) {
	innerErr := io.EOF
	wrapped := ErrorWrap(innerErr, "wrapped error")

	assert.Equal(t, "wrapped error", wrapped.Error())
	assert.ErrorIs(t, wrapped, io.EOF)

	var target error
	assert.True(t, errors.As(wrapped, &target))
	assert.Equal(t, io.EOF, target)
}

func TestErrorAsTranslatableNotTranslatable(t *testing.T) {
	err := io.EOF
	errTr := ErrorAsTranslatable(err)
	assert.Nil(t, errTr)
}
