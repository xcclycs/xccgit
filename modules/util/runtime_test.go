// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCallerFuncName(t *testing.T) {
	s := CallerFuncName()
	assert.Equal(t, "gitea.dev/modules/util.TestCallerFuncName", s)
}

func TestCallerFuncName_WithSkipParent(t *testing.T) {
	// Helper function to test skip functionality
	helperFunc := func() string {
		return CallerFuncName(1) // Skip one level (this helper function)
	}

	result := helperFunc()
	// Should return TestCallerFuncName_WithSkipParent, not the helper function
	assert.Contains(t, result, "TestCallerFuncName_WithSkipParent")
}

func TestCallerFuncName_MultipleSkips(t *testing.T) {
	// Test chain of function calls
	inner := func() string {
		return CallerFuncName(2) // Skip 2 levels
	}
	middle := func() string {
		return inner()
	}

	result := middle()
	// With skip=2, we should get the test function name
	assert.Contains(t, result, "TestCallerFuncName_MultipleSkips")
}

func TestCallerFuncName_ZeroSkip(t *testing.T) {
	result := CallerFuncName(0)
	assert.Contains(t, result, "TestCallerFuncName_ZeroSkip")
}

func TestCallerFuncName_NegativeSkip(t *testing.T) {
	// Negative skip should still work (runtime.Callers will handle it)
	result := CallerFuncName(-1)
	// Should not panic
	assert.NotEmpty(t, result)
}

func BenchmarkCallerFuncName(b *testing.B) {
	// BenchmarkCaller/sprintf-12         	12744829	        95.49 ns/op
	b.Run("sprintf", func(b *testing.B) {
		for b.Loop() {
			_ = fmt.Sprintf("aaaaaaaaaaaaaaaa %s %s %s", "bbbbbbbbbbbbbbbbbbb", b.Name(), "ccccccccccccccccccccc")
		}
	})
	// BenchmarkCaller/caller-12          	10625133	       113.6 ns/op
	// It is almost as fast as fmt.Sprintf
	b.Run("caller", func(b *testing.B) {
		for b.Loop() {
			CallerFuncName()
		}
	})
}
