// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package optional_test

import (
	"testing"

	"gitea.dev/modules/optional"

	"github.com/stretchr/testify/assert"
)

func TestOption(t *testing.T) {
	var uninitialized optional.Option[int]
	assert.False(t, uninitialized.Has())
	assert.Equal(t, int(0), uninitialized.Value())
	assert.Equal(t, int(1), uninitialized.ValueOrDefault(1))

	none := optional.None[int]()
	assert.False(t, none.Has())
	assert.Equal(t, int(0), none.Value())
	assert.Equal(t, int(1), none.ValueOrDefault(1))

	some := optional.Some(1)
	assert.True(t, some.Has())
	assert.Equal(t, int(1), some.Value())
	assert.Equal(t, int(1), some.ValueOrDefault(2))

	noneBool := optional.None[bool]()
	assert.False(t, noneBool.Has())
	assert.False(t, noneBool.Value())
	assert.True(t, noneBool.ValueOrDefault(true))

	someBool := optional.Some(true)
	assert.True(t, someBool.Has())
	assert.True(t, someBool.Value())
	assert.True(t, someBool.ValueOrDefault(false))

	var ptr *int
	assert.False(t, optional.FromPtr(ptr).Has())

	int1 := 1
	opt1 := optional.FromPtr(&int1)
	assert.True(t, opt1.Has())
	assert.Equal(t, int(1), opt1.Value())

	assert.False(t, optional.FromNonDefault("").Has())

	opt2 := optional.FromNonDefault("test")
	assert.True(t, opt2.Has())
	assert.Equal(t, "test", opt2.Value())

	assert.False(t, optional.FromNonDefault(0).Has())

	opt3 := optional.FromNonDefault(1)
	assert.True(t, opt3.Has())
	assert.Equal(t, int(1), opt3.Value())

	opt4 := optional.FromMapLookup(map[string]int{"a": 1}, "a")
	assert.True(t, opt4.Has())
	assert.Equal(t, 1, opt4.Value())
	opt4 = optional.FromMapLookup(map[string]int{"a": 1}, "b")
	assert.False(t, opt4.Has())
}

func Test_ParseBool(t *testing.T) {
	assert.Equal(t, optional.None[bool](), optional.ParseBool(""))
	assert.Equal(t, optional.None[bool](), optional.ParseBool("x"))

	assert.Equal(t, optional.Some(false), optional.ParseBool("0"))
	assert.Equal(t, optional.Some(false), optional.ParseBool("f"))
	assert.Equal(t, optional.Some(false), optional.ParseBool("False"))

	assert.Equal(t, optional.Some(true), optional.ParseBool("1"))
	assert.Equal(t, optional.Some(true), optional.ParseBool("t"))
	assert.Equal(t, optional.Some(true), optional.ParseBool("True"))
}

func TestAssignPtrValue(t *testing.T) {
	t.Run("nil src does nothing", func(t *testing.T) {
		// A nil source pointer must leave target untouched and not flip
		// the "changed" flag — callers depend on this to detect mutations.
		target := 5
		changed := false
		optional.AssignPtrValue(&changed, &target, nil)
		assert.Equal(t, 5, target)
		assert.False(t, changed)
	})

	t.Run("equal values do nothing", func(t *testing.T) {
		// If the proposed value matches the target, no change is recorded.
		target := 5
		changed := false
		src := 5
		optional.AssignPtrValue(&changed, &target, &src)
		assert.Equal(t, 5, target)
		assert.False(t, changed)
	})

	t.Run("different value overwrites and marks changed", func(t *testing.T) {
		target := 5
		changed := false
		src := 7
		optional.AssignPtrValue(&changed, &target, &src)
		assert.Equal(t, 7, target)
		assert.True(t, changed)
	})
}

func TestAssignPtrString(t *testing.T) {
	t.Run("nil src does nothing", func(t *testing.T) {
		// Same contract as AssignPtrValue: nil src is a no-op.
		type name string
		var target name = "old"
		changed := false
		optional.AssignPtrString(&changed, &target, (*name)(nil))
		assert.Equal(t, name("old"), target)
		assert.False(t, changed)
	})

	t.Run("equal strings do nothing", func(t *testing.T) {
		// Equal content must not flip the "changed" flag, even when the
		// underlying named types differ.
		type name string
		var target name = "kept"
		changed := false
		src := "kept"
		optional.AssignPtrString(&changed, &target, &src)
		assert.Equal(t, name("kept"), target)
		assert.False(t, changed)
	})

	t.Run("different string overwrites and marks changed", func(t *testing.T) {
		// The function should handle conversions between named string
		// types and the underlying string type transparently.
		type name string
		var target name = "old"
		changed := false
		src := "new"
		optional.AssignPtrString(&changed, &target, &src)
		assert.Equal(t, name("new"), target)
		assert.True(t, changed)
	})

	t.Run("empty string equals empty string", func(t *testing.T) {
		// Two empty strings compare equal, so an empty src should NOT
		// be considered a change when target is already empty.
		type name string
		var target name = ""
		changed := false
		src := ""
		optional.AssignPtrString(&changed, &target, &src)
		assert.Equal(t, name(""), target)
		assert.False(t, changed)
	})
}
