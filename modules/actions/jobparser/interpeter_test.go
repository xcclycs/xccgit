// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package jobparser

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJobResult(t *testing.T) {
	t.Run("job result struct", func(t *testing.T) {
		result := &JobResult{
			Needs:   []string{"build"},
			Result:  "success",
			Outputs: map[string]string{"key": "value"},
		}

		assert.Equal(t, []string{"build"}, result.Needs)
		assert.Equal(t, "success", result.Result)
		assert.Equal(t, "value", result.Outputs["key"])
	})

	t.Run("empty job result", func(t *testing.T) {
		result := &JobResult{}

		assert.Empty(t, result.Needs)
		assert.Empty(t, result.Result)
		assert.Nil(t, result.Outputs)
	})
}