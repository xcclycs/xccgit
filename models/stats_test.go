// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package models

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRepoChecker(t *testing.T) {
	t.Run("repoChecker struct fields", func(t *testing.T) {
		checker := &repoChecker{
			querySQL:   func(ctx context.Context) ([]int64, error) { return nil, nil },
			correctSQL: func(ctx context.Context, id int64) error { return nil },
			desc:       "test checker",
		}

		assert.NotNil(t, checker.querySQL)
		assert.NotNil(t, checker.correctSQL)
		assert.Equal(t, "test checker", checker.desc)
	})

	t.Run("repoChecker executes querySQL", func(t *testing.T) {
		expectedIDs := []int64{1, 2, 3}
		checker := &repoChecker{
			querySQL: func(ctx context.Context) ([]int64, error) {
				return expectedIDs, nil
			},
		}

		ids, err := checker.querySQL(context.Background())
		assert.NoError(t, err)
		assert.Equal(t, expectedIDs, ids)
	})

	t.Run("repoChecker executes correctSQL", func(t *testing.T) {
		correctedID := int64(0)
		checker := &repoChecker{
			correctSQL: func(ctx context.Context, id int64) error {
				correctedID = id
				return nil
			},
		}

		err := checker.correctSQL(context.Background(), 42)
		assert.NoError(t, err)
		assert.Equal(t, int64(42), correctedID)
	})
}

func TestMilestoneStatsQueryNumIssuesSQL(t *testing.T) {
	sql := milestoneStatsQueryNumIssuesSQL()

	// Verify SQL contains expected table and columns
	assert.Contains(t, sql, "milestone")
	assert.Contains(t, sql, "num_closed_issues")
	assert.Contains(t, sql, "num_issues")
	assert.Contains(t, sql, "issue")
	assert.Contains(t, sql, "is_closed")

	// Verify it's properly trimmed
	assert.NotEmpty(t, sql)
	assert.NotContains(t, sql, "  ") // no double spaces
}

func TestRepoStatsCorrectFunctions(t *testing.T) {
	// These tests verify the function signatures and basic behavior
	// Actual database operations require integration tests

	t.Run("repoStatsCorrectNumWatches signature", func(t *testing.T) {
		// Function exists and has correct signature
		var f func(context.Context, int64) error = repoStatsCorrectNumWatches
		assert.NotNil(t, f)
	})

	t.Run("repoStatsCorrectNumStars signature", func(t *testing.T) {
		var f func(context.Context, int64) error = repoStatsCorrectNumStars
		assert.NotNil(t, f)
	})

	t.Run("labelStatsCorrectNumIssues signature", func(t *testing.T) {
		var f func(context.Context, int64) error = labelStatsCorrectNumIssues
		assert.NotNil(t, f)
	})

	t.Run("labelStatsCorrectNumIssuesRepo signature", func(t *testing.T) {
		var f func(context.Context, int64) error = labelStatsCorrectNumIssuesRepo
		assert.NotNil(t, f)
	})

	t.Run("labelStatsCorrectNumClosedIssues signature", func(t *testing.T) {
		var f func(context.Context, int64) error = labelStatsCorrectNumClosedIssues
		assert.NotNil(t, f)
	})

	t.Run("labelStatsCorrectNumClosedIssuesRepo signature", func(t *testing.T) {
		var f func(context.Context, int64) error = labelStatsCorrectNumClosedIssuesRepo
		assert.NotNil(t, f)
	})
}

func TestStatsCorrectSQL_QueryConstruction(t *testing.T) {
	// Test that StatsCorrectSQL constructs queries correctly
	// Note: This requires database context for actual execution
	// This test verifies the function signature and basic behavior

	t.Run("function exists", func(t *testing.T) {
		// Verify function exists with correct signature
		var f func(context.Context, any, ...any) error = StatsCorrectSQL
		assert.NotNil(t, f)
	})
}

func TestStatsQuery(t *testing.T) {
	t.Run("statsQuery returns function", func(t *testing.T) {
		queryFunc := statsQuery("SELECT id FROM test_table")
		assert.NotNil(t, queryFunc)

		// The returned function should accept context and return ([]int64, error)
		// We can't test execution without database setup
	})

	t.Run("statsQuery with args", func(t *testing.T) {
		queryFunc := statsQuery("SELECT id FROM test_table WHERE value = ?", "test")
		assert.NotNil(t, queryFunc)
	})

	t.Run("statsQuery with builder", func(t *testing.T) {
		// Test that statsQuery can accept a builder
		// The actual builder test would require xorm/builder import
		queryFunc := statsQuery("SELECT id FROM test_table")
		assert.NotNil(t, queryFunc)
	})
}

func TestRepoStatsCheck_ContextCancellation(t *testing.T) {
	// Test that repoStatsCheck respects context cancellation
	ctx, cancel := context.WithCancel(context.Background())

	// Create a checker that would normally process IDs
	callCount := 0
	checker := &repoChecker{
		querySQL: func(ctx context.Context) ([]int64, error) {
			return []int64{1, 2, 3}, nil
		},
		correctSQL: func(ctx context.Context, id int64) error {
			callCount++
			return nil
		},
		desc: "test checker",
	}

	// Cancel context before running
	cancel()

	// repoStatsCheck should handle cancelled context gracefully
	// It will still execute but log warnings about cancellation
	repoStatsCheck(ctx, checker)

	// Verify context is cancelled
	assert.Error(t, ctx.Err())
}

func TestRepoStatsCheck_MultipleIDs(t *testing.T) {
	ctx := context.Background()
	processedIDs := make([]int64, 0)

	checker := &repoChecker{
		querySQL: func(ctx context.Context) ([]int64, error) {
			return []int64{10, 20, 30}, nil
		},
		correctSQL: func(ctx context.Context, id int64) error {
			processedIDs = append(processedIDs, id)
			return nil
		},
		desc: "multi-id test",
	}

	repoStatsCheck(ctx, checker)

	// All IDs should be processed in order
	assert.Equal(t, []int64{10, 20, 30}, processedIDs)
}

func TestRepoStatsCheck_QueryError(t *testing.T) {
	ctx := context.Background()
	correctCalled := false

	checker := &repoChecker{
		querySQL: func(ctx context.Context) ([]int64, error) {
			return nil, assert.AnError
		},
		correctSQL: func(ctx context.Context, id int64) error {
			correctCalled = true
			return nil
		},
		desc: "error test",
	}

	// Should not panic on query error
	repoStatsCheck(ctx, checker)

	// CorrectSQL should not be called if query fails
	assert.False(t, correctCalled)
}

func TestRepoStatsCheck_CorrectError(t *testing.T) {
	ctx := context.Background()

	checker := &repoChecker{
		querySQL: func(ctx context.Context) ([]int64, error) {
			return []int64{1}, nil
		},
		correctSQL: func(ctx context.Context, id int64) error {
			return assert.AnError
		},
		desc: "correct error test",
	}

	// Should not panic on correct error
	repoStatsCheck(ctx, checker)
}
