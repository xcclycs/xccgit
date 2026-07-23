// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPaginateSlice(t *testing.T) {
	stringSlice := []string{"a", "b", "c", "d", "e"}
	result, ok := PaginateSlice(stringSlice, 1, 2).([]string)
	assert.True(t, ok)
	assert.Equal(t, []string{"a", "b"}, result)

	result, ok = PaginateSlice(stringSlice, 100, 2).([]string)
	assert.True(t, ok)
	assert.Equal(t, []string{}, result)

	result, ok = PaginateSlice(stringSlice, 3, 2).([]string)
	assert.True(t, ok)
	assert.Equal(t, []string{"e"}, result)

	result, ok = PaginateSlice(stringSlice, 1, 0).([]string)
	assert.True(t, ok)
	assert.Equal(t, []string{"a", "b", "c", "d", "e"}, result)

	result, ok = PaginateSlice(stringSlice, 1, -1).([]string)
	assert.True(t, ok)
	assert.Equal(t, []string{"a", "b", "c", "d", "e"}, result)

	type Test struct {
		Val int
	}

	testVar := []*Test{{Val: 2}, {Val: 3}, {Val: 4}}
	testVar, ok = PaginateSlice(testVar, 1, 50).([]*Test)
	assert.True(t, ok)
	assert.Equal(t, []*Test{{Val: 2}, {Val: 3}, {Val: 4}}, testVar)

	testVar, ok = PaginateSlice(testVar, 2, 2).([]*Test)
	assert.True(t, ok)
	assert.Equal(t, []*Test{{Val: 4}}, testVar)
}

func TestPaginateSlice_EdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		slice     any
		page      int
		pageSize  int
		want      any
		wantPanic bool
	}{
		{
			name:     "empty slice",
			slice:    []string{},
			page:     1,
			pageSize: 10,
			want:     []string{},
		},
		{
			name:     "single element - page 1",
			slice:    []int{42},
			page:     1,
			pageSize: 10,
			want:     []int{42},
		},
		{
			name:     "page exceeds slice length",
			slice:    []int{1, 2, 3},
			page:     10,
			pageSize: 1,
			want:     []int{},
		},
		{
			name:     "page 0 returns original slice",
			slice:    []int{1, 2, 3},
			page:     0,
			pageSize: 10,
			want:     []int{1, 2, 3},
		},
		{
			name:     "negative page returns original slice",
			slice:    []int{1, 2, 3},
			page:     -1,
			pageSize: 10,
			want:     []int{1, 2, 3},
		},
		{
			name:     "negative pageSize returns original slice",
			slice:    []int{1, 2, 3},
			page:     1,
			pageSize: -5,
			want:     []int{1, 2, 3},
		},
		{
			name:     "pageSize larger than slice",
			slice:    []string{"a", "b"},
			page:     1,
			pageSize: 100,
			want:     []string{"a", "b"},
		},
		{
			name:     "page size exactly matches slice",
			slice:    []int{1, 2, 3},
			page:     1,
			pageSize: 3,
			want:     []int{1, 2, 3},
		},
		{
			name:     "last page partial results",
			slice:    []int{1, 2, 3, 4, 5},
			page:     2,
			pageSize: 3,
			want:     []int{4, 5},
		},
		{
			name:     "non-slice input returns unchanged",
			slice:    "not a slice",
			page:     1,
			pageSize: 10,
			want:     "not a slice",
		},
		{
			name:     "nil input returns nil",
			slice:    nil,
			page:     1,
			pageSize: 10,
			want:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PaginateSlice(tt.slice, tt.page, tt.pageSize)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestPaginateSlice_PointerSlices(t *testing.T) {
	type Item struct {
		ID   int
		Name string
	}

	items := []*Item{
		{ID: 1, Name: "first"},
		{ID: 2, Name: "second"},
		{ID: 3, Name: "third"},
		{ID: 4, Name: "fourth"},
	}

	result, ok := PaginateSlice(items, 1, 2).([]*Item)
	assert.True(t, ok)
	assert.Len(t, result, 2)
	assert.Equal(t, 1, result[0].ID)
	assert.Equal(t, 2, result[1].ID)

	result, ok = PaginateSlice(items, 2, 2).([]*Item)
	assert.True(t, ok)
	assert.Len(t, result, 2)
	assert.Equal(t, 3, result[0].ID)
	assert.Equal(t, 4, result[1].ID)
}

func TestPaginateSlice_InterfaceSlice(t *testing.T) {
	var slice []interface{}
	slice = append(slice, "string", 42, true)

	result, ok := PaginateSlice(slice, 1, 2).([]interface{})
	assert.True(t, ok)
	assert.Len(t, result, 2)
	assert.Equal(t, "string", result[0])
	assert.Equal(t, 42, result[1])
}
