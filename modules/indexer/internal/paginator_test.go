// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package internal

import (
	"math"
	"testing"

	"gitea.dev/models/db"
	"github.com/stretchr/testify/assert"
)

func TestParsePaginator(t *testing.T) {
	tests := []struct {
		name     string
		paginator *db.ListOptions
		maxNums  []int
		wantSkip int
		wantLimit int
	}{
		{
			name:     "nil paginator",
			paginator: nil,
			maxNums:  nil,
			wantSkip: 0,
			wantLimit: math.MaxInt32,
		},
		{
			name:     "list all",
			paginator: &db.ListOptions{ListAll: true},
			maxNums:  nil,
			wantSkip: 0,
			wantLimit: math.MaxInt32,
		},
		{
			name:     "zero page size",
			paginator: &db.ListOptions{Page: 1, PageSize: 0},
			maxNums:  nil,
			wantSkip: 0,
			wantLimit: 0,
		},
		{
			name:     "first page",
			paginator: &db.ListOptions{Page: 1, PageSize: 10},
			maxNums:  nil,
			wantSkip: 0,
			wantLimit: 10,
		},
		{
			name:     "second page",
			paginator: &db.ListOptions{Page: 2, PageSize: 10},
			maxNums:  nil,
			wantSkip: 10,
			wantLimit: 10,
		},
		{
			name:     "third page with different size",
			paginator: &db.ListOptions{Page: 3, PageSize: 20},
			maxNums:  nil,
			wantSkip: 40,
			wantLimit: 20,
		},
		{
			name:     "with maxNums",
			paginator: &db.ListOptions{Page: 1, PageSize: 100},
			maxNums:  []int{50},
			wantSkip: 0,
			wantLimit: 50,
		},
		{
			name:     "list all with maxNums",
			paginator: &db.ListOptions{ListAll: true},
			maxNums:  []int{50},
			wantSkip: 0,
			wantLimit: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			skip, limit := ParsePaginator(tt.paginator, tt.maxNums...)
			assert.Equal(t, tt.wantSkip, skip)
			assert.Equal(t, tt.wantLimit, limit)
		})
	}
}