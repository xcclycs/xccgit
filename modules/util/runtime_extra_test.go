// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func callerHelper0() string {
	return CallerFuncName()
}

func callerHelper1(skip int) string {
	return CallerFuncName(skip)
}

func TestCallerFuncName_DefaultSkip(t *testing.T) {
	// With default skip=0, should return the name of the function that called CallerFuncName,
	// which is callerHelper0
	name := callerHelper0()
	require.NotEmpty(t, name)
	// The helper function name should be in the result
	assert.Contains(t, name, "callerHelper0")
}

func TestCallerFuncName_WithSkipParent(t *testing.T) {
	// skip=0 -> callerHelper1
	name := callerHelper1(0)
	require.NotEmpty(t, name)
	assert.Contains(t, name, "callerHelper1")

	// skip=1 -> this test function itself
	name2 := callerHelper1(1)
	require.NotEmpty(t, name2)
	assert.Contains(t, name2, "TestCallerFuncName_WithSkipParent")
}

func TestCallerFuncName_HigherSkip(t *testing.T) {
	// skip=2 should still not panic and should return something
	// (it might hit a runtime function or top-level)
	name := callerHelper1(2)
	// Even if it's not our function, it shouldn't panic
	assert.NotNil(t, name)
}

func TestCallerFuncName_DirectCall(t *testing.T) {
	// Call CallerFuncName directly from this test
	name := CallerFuncName()
	require.NotEmpty(t, name)
	assert.Contains(t, name, "TestCallerFuncName_DirectCall")
}
