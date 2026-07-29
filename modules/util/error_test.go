// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"errors"
	"fmt"
	"html/template"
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
		name        string
		unwrap      error
		message     string
		args        []any
		wantMessage string
		wantUnwrap  error
	}{
		{
			name:        "wrap with simple message",
			unwrap:      io.EOF,
			message:     "failed to read file",
			args:        nil,
			wantMessage: "failed to read file",
			wantUnwrap:  io.EOF,
		},
		{
			name:        "wrap with formatted message",
			unwrap:      io.ErrUnexpectedEOF,
			message:     "failed at position %d in %s",
			args:        []any{42, "test.txt"},
			wantMessage: "failed at position 42 in test.txt",
			wantUnwrap:  io.ErrUnexpectedEOF,
		},
		{
			name:        "wrap nil error",
			unwrap:      nil,
			message:     "something went wrong",
			args:        nil,
			wantMessage: "something went wrong",
			wantUnwrap:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ErrorWrap(tt.unwrap, tt.message, tt.args...)
			assert.Equal(t, tt.wantMessage, err.Error())

			if tt.wantUnwrap != nil {
				assert.ErrorIs(t, err, tt.wantUnwrap)
			}
		})
	}
}

func TestErrorTypes(t *testing.T) {
	t.Run("ErrInvalidArgument helpers", func(t *testing.T) {
		err := NewInvalidArgumentErrorf("invalid parameter %s", "name")
		assert.ErrorIs(t, err, ErrInvalidArgument)
		assert.Equal(t, "invalid parameter name", err.Error())
		assert.True(t, errors.Is(err, ErrInvalidArgument))
	})

	t.Run("ErrPermissionDenied helpers", func(t *testing.T) {
		err := NewPermissionDeniedErrorf("access denied to %s", "resource")
		assert.ErrorIs(t, err, ErrPermissionDenied)
		assert.Equal(t, "access denied to resource", err.Error())
		assert.True(t, errors.Is(err, ErrPermissionDenied))
	})

	t.Run("ErrAlreadyExist helpers", func(t *testing.T) {
		err := NewAlreadyExistErrorf("resource %s already exists", "file.txt")
		assert.ErrorIs(t, err, ErrAlreadyExist)
		assert.Equal(t, "resource file.txt already exists", err.Error())
		assert.True(t, errors.Is(err, ErrAlreadyExist))
	})

	t.Run("ErrNotExist helpers", func(t *testing.T) {
		err := NewNotExistErrorf("resource %s not found", "config.yaml")
		assert.ErrorIs(t, err, ErrNotExist)
		assert.Equal(t, "resource config.yaml not found", err.Error())
		assert.True(t, errors.Is(err, ErrNotExist))
	})
}

func TestErrorWrapper(t *testing.T) {
	t.Run("Error method returns message", func(t *testing.T) {
		wrapper := errorWrapper{
			Message: "custom error message",
			Err:     io.EOF,
		}
		assert.Equal(t, "custom error message", wrapper.Error())
	})

	t.Run("Unwrap returns underlying error", func(t *testing.T) {
		wrapper := errorWrapper{
			Message: "wrapper message",
			Err:     io.ErrUnexpectedEOF,
		}
		unwrapped := wrapper.Unwrap()
		assert.Equal(t, io.ErrUnexpectedEOF, unwrapped)
	})

	t.Run("error chain", func(t *testing.T) {
		err1 := io.EOF
		err2 := ErrorWrap(err1, "level 2")
		err3 := ErrorWrap(err2, "level 3")

		// Should be able to find original error through chain
		assert.ErrorIs(t, err3, io.EOF)
		assert.Equal(t, "level 3", err3.Error())
	})
}

func TestErrorAsTranslatable(t *testing.T) {
	t.Run("returns nil for non-translatable error", func(t *testing.T) {
		err := io.EOF
		result := ErrorAsTranslatable(err)
		assert.Nil(t, result)
	})

	t.Run("returns translatable wrapper", func(t *testing.T) {
		err := ErrorWrapTranslatable(io.EOF, "error.key", "arg1", "arg2")
		result := ErrorAsTranslatable(err)
		assert.NotNil(t, result)
		assert.Equal(t, "error.key", result.(*errorTranslatableWrapper).trKey)
		assert.Equal(t, []any{"arg1", "arg2"}, result.(*errorTranslatableWrapper).trArgs)
	})

	t.Run("nested translatable error", func(t *testing.T) {
		translatable := ErrorWrapTranslatable(io.EOF, "original.key", "arg")
		wrapped := ErrorWrap(translatable, "wrapped message")

		result := ErrorAsTranslatable(wrapped)
		assert.NotNil(t, result)
		assert.Equal(t, "original.key", result.(*errorTranslatableWrapper).trKey)
	})
}

func TestErrorLocaleTranslator(t *testing.T) {
	// Mock translator for testing
	mockTranslator := &mockLocaleTranslator{}

	t.Run("Translate method", func(t *testing.T) {
		err := ErrorWrapTranslatable(io.EOF, "error.not.found", "file.txt")
		translatable := err.(ErrorTranslatable)

		result := translatable.Translate(mockTranslator)
		assert.Contains(t, string(result), "error.not.found")
	})
}

// Mock translator for testing
type mockLocaleTranslator struct{}

func (m *mockLocaleTranslator) Tr(key string, args ...any) template.HTML {
	return template.HTML(key + " " + fmt.Sprint(args...))
}
