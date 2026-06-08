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

func Test_AssignPtrValue(t *testing.T) {
	t.Run("src nil leaves target and changed unchanged", func(t *testing.T) {
		target := "old"
		changed := false
		optional.AssignPtrValue(&changed, &target, nil)
		assert.Equal(t, "old", target)
		assert.False(t, changed)
	})

	t.Run("equal value does not set changed to true", func(t *testing.T) {
		// The function only flips *changed to true on a real change; it
		// does NOT reset it. A pre-set true is therefore preserved.
		target := "same"
		changed := true
		optional.AssignPtrValue(&changed, &target, &target)
		assert.Equal(t, "same", target)
		assert.True(t, changed, "changed must not be cleared on equal values")

		changed = false
		optional.AssignPtrValue(&changed, &target, &target)
		assert.Equal(t, "same", target)
		assert.False(t, changed)
	})

	t.Run("different value updates target and reports changed true", func(t *testing.T) {
		target := "old"
		changed := false
		newVal := "new"
		optional.AssignPtrValue(&changed, &target, &newVal)
		assert.Equal(t, "new", target)
		assert.True(t, changed)
	})

	t.Run("works on integer type", func(t *testing.T) {
		target := 42
		changed := false
		src := 100
		optional.AssignPtrValue(&changed, &target, &src)
		assert.Equal(t, 100, target)
		assert.True(t, changed)
	})
}

func Test_AssignPtrString(t *testing.T) {
	t.Run("src nil leaves target and changed unchanged", func(t *testing.T) {
		type myString string
		target := myString("old")
		changed := false
		var src *string
		optional.AssignPtrString(&changed, &target, src)
		assert.Equal(t, myString("old"), target)
		assert.False(t, changed)
	})

	t.Run("equal string does not set changed to true", func(t *testing.T) {
		type myString string
		target := myString("same")
		changed := true
		src := "same"
		optional.AssignPtrString(&changed, &target, &src)
		assert.Equal(t, myString("same"), target)
		assert.True(t, changed, "changed must not be cleared on equal values")
	})

	t.Run("different string updates target and reports changed true", func(t *testing.T) {
		type myString string
		target := myString("old")
		changed := false
		src := "new"
		optional.AssignPtrString(&changed, &target, &src)
		assert.Equal(t, myString("new"), target)
		assert.True(t, changed)
	})
}
