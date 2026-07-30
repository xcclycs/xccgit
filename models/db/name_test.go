// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package db

import (
	"errors"
	"testing"

	"gitea.dev/modules/util"

	"github.com/stretchr/testify/assert"
)

func TestIsUsableName(t *testing.T) {
	t.Run("OK", func(t *testing.T) {
		// Plain usable name is accepted.
		assert.NoError(t, IsUsableName(nil, nil, "valid-name"))
		// Surrounding whitespace is trimmed before validation.
		assert.NoError(t, IsUsableName(nil, nil, "  valid-name  "))
		// Mixed case is normalized to lowercase before the reserved lookup,
		// and the reserved list is matched case-sensitively against the
		// already-lowered name (so "ADMIN" reserved only blocks "admin").
		assert.NoError(t, IsUsableName([]string{"ADMIN"}, nil, "  Admin  "))
	})

	t.Run("Empty", func(t *testing.T) {
		// Empty name (or only whitespace) is rejected as invalid argument.
		err := IsUsableName(nil, nil, "")
		assert.Error(t, err)
		assert.True(t, errors.Is(err, util.ErrInvalidArgument))

		err = IsUsableName(nil, nil, "   ")
		assert.Error(t, err)
		assert.True(t, errors.Is(err, util.ErrInvalidArgument))
	})

	t.Run("Reserved", func(t *testing.T) {
		err := IsUsableName([]string{"admin", "www"}, nil, "admin")
		assert.Error(t, err)
		assert.True(t, IsErrNameReserved(err))

		var reserved ErrNameReserved
		assert.True(t, errors.As(err, &reserved))
		assert.Equal(t, "admin", reserved.Name)
		// Reserved name should unwrap to util.ErrInvalidArgument so callers can
		// use util.IsInvalidArgument as a single check.
		assert.ErrorIs(t, err, util.ErrInvalidArgument)
	})

	t.Run("PatternSuffix", func(t *testing.T) {
		// Patterns starting with "*" match by suffix.
		err := IsUsableName(nil, []string{"*.wiki"}, "myrepo.wiki")
		assert.Error(t, err)
		assert.True(t, IsErrNamePatternNotAllowed(err))

		var pat ErrNamePatternNotAllowed
		assert.True(t, errors.As(err, &pat))
		assert.Equal(t, "*.wiki", pat.Pattern)
		assert.ErrorIs(t, err, util.ErrInvalidArgument)
	})

	t.Run("PatternPrefix", func(t *testing.T) {
		// Patterns ending with "*" match by prefix.
		err := IsUsableName(nil, []string{"draft-*"}, "draft-123")
		assert.Error(t, err)
		assert.True(t, IsErrNamePatternNotAllowed(err))

		// Pattern that is only a "*" should match every non-empty name.
		err = IsUsableName(nil, []string{"*"}, "anything")
		assert.True(t, IsErrNamePatternNotAllowed(err))
	})

	t.Run("ReservedBeforePattern", func(t *testing.T) {
		// Reserved exact-match should win over pattern matching.
		err := IsUsableName([]string{"myrepo.wiki"}, []string{"*.wiki"}, "myrepo.wiki")
		assert.True(t, IsErrNameReserved(err))
	})

	t.Run("PatternMiss", func(t *testing.T) {
		// Names that do not match any pattern are accepted.
		assert.NoError(t, IsUsableName(nil, []string{"*.wiki", "draft-*"}, "myrepo"))
		assert.NoError(t, IsUsableName(nil, []string{"*.wiki", "draft-*"}, "final-123"))
	})
}
