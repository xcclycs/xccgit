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

	// Test Union
	s1 := SetOf("a", "b")
	s2 := SetOf("b", "c")
	s3 := SetOf("d")
	union := s1.Union(s2, s3)
	assert.True(t, union.Contains("a"))
	assert.True(t, union.Contains("b"))
	assert.True(t, union.Contains("c"))
	assert.True(t, union.Contains("d"))
	assert.False(t, union.Contains("e"))

	// Test Union with empty sets
	emptySet := make(Set[string])
	unionEmpty := s1.Union(emptySet)
	assert.True(t, unionEmpty.Contains("a"))
	assert.True(t, unionEmpty.Contains("b"))
	assert.False(t, unionEmpty.Contains("c"))
}
