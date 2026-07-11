// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package git

import (
	"testing"

	repo_model "gitea.dev/models/repo"
	"gitea.dev/modules/git"

	"github.com/stretchr/testify/assert"
)

func TestCompareInfoIsSameRepository(t *testing.T) {
	repo1 := &repo_model.Repository{ID: 1}
	repo2 := &repo_model.Repository{ID: 2}

	tests := []struct {
		name     string
		ci       CompareInfo
		expected bool
	}{
		{
			name: "same repository",
			ci: CompareInfo{
				BaseRepo: repo1,
				HeadRepo: repo1,
			},
			expected: true,
		},
		{
			name: "different repositories",
			ci: CompareInfo{
				BaseRepo: repo1,
				HeadRepo: repo2,
			},
			expected: false,
		},
		{
			name: "same repository with different refs",
			ci: CompareInfo{
				BaseRepo: repo1,
				HeadRepo: repo1,
				BaseRef:  git.RefName("refs/heads/main"),
				HeadRef:  git.RefName("refs/heads/feature"),
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.ci.IsSameRepository()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCompareInfoIsSameRef(t *testing.T) {
	repo1 := &repo_model.Repository{ID: 1}
	repo2 := &repo_model.Repository{ID: 2}

	tests := []struct {
		name     string
		ci       CompareInfo
		expected bool
	}{
		{
			name: "same repository and same ref",
			ci: CompareInfo{
				BaseRepo: repo1,
				HeadRepo: repo1,
				BaseRef:  git.RefName("refs/heads/main"),
				HeadRef:  git.RefName("refs/heads/main"),
			},
			expected: true,
		},
		{
			name: "same repository but different ref",
			ci: CompareInfo{
				BaseRepo: repo1,
				HeadRepo: repo1,
				BaseRef:  git.RefName("refs/heads/main"),
				HeadRef:  git.RefName("refs/heads/feature"),
			},
			expected: false,
		},
		{
			name: "different repository - cannot be same ref",
			ci: CompareInfo{
				BaseRepo: repo1,
				HeadRepo: repo2,
				BaseRef:  git.RefName("refs/heads/main"),
				HeadRef:  git.RefName("refs/heads/main"),
			},
			expected: false,
		},
		{
			name: "same repository with tag refs",
			ci: CompareInfo{
				BaseRepo: repo1,
				HeadRepo: repo1,
				BaseRef:  git.RefName("refs/tags/v1.0"),
				HeadRef:  git.RefName("refs/tags/v1.0"),
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.ci.IsSameRef()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCompareInfoDirectComparison(t *testing.T) {
	tests := []struct {
		name     string
		ci       CompareInfo
		expected bool
	}{
		{
			name: "direct comparison with '..' separator",
			ci: CompareInfo{
				CompareSeparator: "..",
			},
			expected: true,
		},
		{
			name: "three-dot comparison with '...' separator",
			ci: CompareInfo{
				CompareSeparator: "...",
			},
			expected: false,
		},
		{
			name: "empty separator",
			ci: CompareInfo{
				CompareSeparator: "",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.ci.DirectComparison()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCompareInfoCompareBase(t *testing.T) {
	// Test the CompareBase field semantics
	t.Run("merge base for three-dot comparison", func(t *testing.T) {
		ci := CompareInfo{
			CompareSeparator: "...",
			CompareBase:      "abc123", // merge base commit
		}
		assert.Equal(t, "abc123", ci.CompareBase)
		// For "...", CompareBase is the merge base (or empty for no merge base)
	})

	t.Run("base commit for two-dot comparison", func(t *testing.T) {
		ci := CompareInfo{
			CompareSeparator: "..",
			CompareBase:      "base123", // base commit ID
		}
		assert.Equal(t, "base123", ci.CompareBase)
		// For "..", CompareBase is the base commit ID directly
	})

	t.Run("empty CompareBase indicates unrelated branches", func(t *testing.T) {
		ci := CompareInfo{
			CompareSeparator: "...",
			CompareBase:      "", // no merge base - branches are unrelated
		}
		assert.Empty(t, ci.CompareBase)
	})
}