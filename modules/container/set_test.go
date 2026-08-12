// Copyright 2022 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package container

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSet(t *testing.T) {
	s := make(Set[string])

	assert.True(t, s.Add("key1"))
	assert.False(t, s.Add("key1"))
	assert.True(t, s.Add("key2"))

	assert.True(t, s.Contains("key1"))
	assert.True(t, s.Contains("key2"))
	assert.True(t, s.Contains("key1", "key2"))
	assert.False(t, s.Contains("key3"))
	assert.False(t, s.Contains("key1", "key3"))

	assert.True(t, s.Remove("key2"))
	assert.False(t, s.Contains("key2"))

	assert.False(t, s.Remove("key3"))

	s.AddMultiple("key4", "key5")
	assert.True(t, s.Contains("key4"))
	assert.True(t, s.Contains("key5"))

	s = SetOf("key6", "key7")
	assert.False(t, s.Contains("key1"))
	assert.True(t, s.Contains("key6"))
	assert.True(t, s.Contains("key7"))
}

func TestSetUnion(t *testing.T) {
	s1 := SetOf("a", "b")
	s2 := SetOf("b", "c")
	s3 := SetOf("c", "d")

	union := s1.Union(s2)
	assert.True(t, union.Contains("a", "b", "c"))
	assert.False(t, union.Contains("d"))

	union = s1.Union(s2, s3)
	assert.True(t, union.Contains("a", "b", "c", "d"))

	empty := Set[string]{}
	union = empty.Union()
	assert.Len(t, union.Values(), 0)

	union = s1.Union(empty)
	assert.True(t, union.Contains("a", "b"))
	assert.Len(t, union.Values(), 2)

	union = empty.Union(s1)
	assert.True(t, union.Contains("a", "b"))
}

func TestSetValues(t *testing.T) {
	s := SetOf("x", "y", "z")
	vals := s.Values()
	assert.Len(t, vals, 3)
	assert.Contains(t, vals, "x")
	assert.Contains(t, vals, "y")
	assert.Contains(t, vals, "z")

	empty := Set[string]{}
	assert.Len(t, empty.Values(), 0)
}
