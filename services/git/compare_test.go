// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package git

import (
	"testing"

	repo_model "gitea.dev/models/repo"
	"gitea.dev/modules/git"

	"github.com/stretchr/testify/assert"
)

func TestCompareInfo_IsSameRepository(t *testing.T) {
	ci := &CompareInfo{
		BaseRepo: &repo_model.Repository{ID: 1},
		HeadRepo: &repo_model.Repository{ID: 1},
	}
	assert.True(t, ci.IsSameRepository())

	ci.HeadRepo.ID = 2
	assert.False(t, ci.IsSameRepository())
}

func TestCompareInfo_IsSameRef(t *testing.T) {
	t.Run("same repo same ref", func(t *testing.T) {
		ci := &CompareInfo{
			BaseRepo: &repo_model.Repository{ID: 1},
			HeadRepo: &repo_model.Repository{ID: 1},
			BaseRef:  git.RefName("refs/heads/main"),
			HeadRef:  git.RefName("refs/heads/main"),
		}
		assert.True(t, ci.IsSameRef())
	})

	t.Run("same repo different ref", func(t *testing.T) {
		ci := &CompareInfo{
			BaseRepo: &repo_model.Repository{ID: 1},
			HeadRepo: &repo_model.Repository{ID: 1},
			BaseRef:  git.RefName("refs/heads/main"),
			HeadRef:  git.RefName("refs/heads/dev"),
		}
		assert.False(t, ci.IsSameRef())
	})

	t.Run("different repo same ref", func(t *testing.T) {
		ci := &CompareInfo{
			BaseRepo: &repo_model.Repository{ID: 1},
			HeadRepo: &repo_model.Repository{ID: 2},
			BaseRef:  git.RefName("refs/heads/main"),
			HeadRef:  git.RefName("refs/heads/main"),
		}
		assert.False(t, ci.IsSameRef())
	})

	t.Run("different repo different ref", func(t *testing.T) {
		ci := &CompareInfo{
			BaseRepo: &repo_model.Repository{ID: 1},
			HeadRepo: &repo_model.Repository{ID: 2},
			BaseRef:  git.RefName("refs/heads/main"),
			HeadRef:  git.RefName("refs/heads/dev"),
		}
		assert.False(t, ci.IsSameRef())
	})
}

func TestCompareInfo_DirectComparison(t *testing.T) {
	t.Run("direct comparison", func(t *testing.T) {
		ci := &CompareInfo{CompareSeparator: ".."}
		assert.True(t, ci.DirectComparison())
	})

	t.Run("triple dot merge base", func(t *testing.T) {
		ci := &CompareInfo{CompareSeparator: "..."}
		assert.False(t, ci.DirectComparison())
	})

	t.Run("empty separator", func(t *testing.T) {
		ci := &CompareInfo{}
		assert.False(t, ci.DirectComparison())
	})
}
