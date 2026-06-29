// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFilenameIndexerID(t *testing.T) {
	tests := []struct {
		name     string
		repoID   int64
		filename string
		want     string
	}{
		{
			name:     "simple case",
			repoID:   1,
			filename: "README.md",
			want:     "1_README.md",
		},
		{
			name:     "larger repo ID",
			repoID:   62,
			filename: "avocado.md",
			want:     "1q_avocado.md",
		},
		{
			name:     "filename with path",
			repoID:   100,
			filename: "potato/ham.md",
			want:     "2s_potato/ham.md",
		},
		{
			name:     "filename with underscore",
			repoID:   5,
			filename: "my_file.txt",
			want:     "5_my_file.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FilenameIndexerID(tt.repoID, tt.filename)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseIndexerID(t *testing.T) {
	tests := []struct {
		name         string
		indexerID    string
		wantRepoID   int64
		wantFilename string
	}{
		{
			name:         "simple case",
			indexerID:    "1_README.md",
			wantRepoID:   1,
			wantFilename: "README.md",
		},
		{
			name:         "larger repo ID",
			indexerID:    "1q_avocado.md",
			wantRepoID:   62,
			wantFilename: "avocado.md",
		},
		{
			name:         "filename with path",
			indexerID:    "2s_potato/ham.md",
			wantRepoID:   100,
			wantFilename: "potato/ham.md",
		},
		{
			name:         "filename with underscore",
			indexerID:    "5_my_file.txt",
			wantRepoID:   5,
			wantFilename: "my_file.txt",
		},
		{
			name:         "no underscore invalid base36",
			indexerID:    "norepo!",
			wantRepoID:   0,
			wantFilename: "",
		},
		{
			name:         "empty string",
			indexerID:    "",
			wantRepoID:   0,
			wantFilename: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoID, filename := ParseIndexerID(tt.indexerID)
			assert.Equal(t, tt.wantRepoID, repoID)
			assert.Equal(t, tt.wantFilename, filename)
		})
	}
}

func TestFilenameOfIndexerID(t *testing.T) {
	tests := []struct {
		name      string
		indexerID string
		want      string
	}{
		{
			name:      "simple case",
			indexerID: "1_README.md",
			want:      "README.md",
		},
		{
			name:      "larger repo ID",
			indexerID: "1q_avocado.md",
			want:      "avocado.md",
		},
		{
			name:      "filename with path",
			indexerID: "2s_potato/ham.md",
			want:      "potato/ham.md",
		},
		{
			name:      "filename with underscore",
			indexerID: "5_my_file.txt",
			want:      "my_file.txt",
		},
		{
			name:      "no underscore",
			indexerID: "norepo",
			want:      "",
		},
		{
			name:      "empty string",
			indexerID: "",
			want:      "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FilenameOfIndexerID(tt.indexerID)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFilenameMatchIndexPos(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    [2]int
	}{
		{
			name:    "empty content",
			content: "",
			want:    [2]int{0, 0},
		},
		{
			name:    "single line",
			content: "line1",
			want:    [2]int{0, 5},
		},
		{
			name:    "exactly seven lines",
			content: "line1\nline2\nline3\nline4\nline5\nline6\nline7\n",
			want:    [2]int{0, 35},
		},
		{
			name:    "more than seven lines",
			content: "line1\nline2\nline3\nline4\nline5\nline6\nline7\nline8\nline9",
			want:    [2]int{0, 35},
		},
		{
			name:    "less than seven lines",
			content: "line1\nline2\nline3",
			want:    [2]int{0, 17},
		},
		{
			name:    "no newlines",
			content: "this is a very long line with no newlines at all",
			want:    [2]int{0, 48},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := FilenameMatchIndexPos(tt.content)
			assert.Equal(t, tt.want[0], start)
			assert.Equal(t, tt.want[1], end)
		})
	}
}