// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoundByLargestRemainder(t *testing.T) {
	t.Run("RoundsToOneDecimal", func(t *testing.T) {
		// Even simple fractions should be rounded to 1 decimal place.
		// Map iteration is non-deterministic, so we check invariant properties:
		//   * sum equals target,
		//   * exactly one entry received the extra 0.1 (largest remainder rule).
		percs := map[string]float32{"a": 33.3333, "b": 33.3333, "c": 33.3333}
		roundByLargestRemainder(percs, 100)

		var sum float32
		var at33d4, at33d3 int
		for _, v := range percs {
			sum += v
			if math.Abs(float64(v-33.4)) < 0.01 {
				at33d4++
			} else if math.Abs(float64(v-33.3)) < 0.01 {
				at33d3++
			}
		}
		assert.InDelta(t, 100.0, sum, 0.01)
		assert.Equal(t, 1, at33d4, "exactly one value should round up to 33.4")
		assert.Equal(t, 2, at33d3, "exactly two values should stay at 33.3")
	})

	t.Run("DistributesToLargestRemainder", func(t *testing.T) {
		// Values that already sum to target (0.5+0.5+99 = 100) must be preserved
		// exactly because leftToDistribute ends at 0.
		percs := map[string]float32{"a": 0.5, "b": 0.5, "c": 99.0}
		roundByLargestRemainder(percs, 100)
		// Each entry is at most 0.1 off after rounding.
		for k, v := range percs {
			assert.LessOrEqual(t, math.Abs(float64(v*10-math.Round(float64(v*10)))), 0.0001, "key %s has non-rounded value %v", k, v)
		}
		// Sums to target (within float error).
		var sum float32
		for _, v := range percs {
			sum += v
		}
		assert.InDelta(t, 100.0, sum, 0.05)
	})

	t.Run("Empty", func(t *testing.T) {
		// Rounding an empty map is a no-op and must not panic.
		percs := map[string]float32{}
		assert.NotPanics(t, func() { roundByLargestRemainder(percs, 100) })
	})
}

func TestLanguageStatListGetLanguagePercentages(t *testing.T) {
	sumPercentages := func(percs map[string]float32) float32 {
		var s float32
		for _, v := range percs {
			s += v
		}
		return s
	}

	t.Run("Empty", func(t *testing.T) {
		// An empty stat list yields no languages.
		stats := LanguageStatList{}
		percs := stats.getLanguagePercentages()
		assert.Empty(t, percs)
	})

	t.Run("Single", func(t *testing.T) {
		// A single language at 100% must round to 100.0 (no "other" bucket).
		stats := LanguageStatList{{Language: "Go", Size: 1000}}
		percs := stats.getLanguagePercentages()
		assert.NotContains(t, percs, "other")
		assert.Equal(t, float32(100.0), percs["Go"])
		assert.InDelta(t, 100.0, sumPercentages(percs), 0.1)
	})

	t.Run("BelowThresholdGoesToOther", func(t *testing.T) {
		// Languages with <= 0.1% share are bucketed into "other".
		// 1 byte out of 100000 is 0.001% which is <= 0.1, so it goes to other.
		stats := LanguageStatList{
			{Language: "Go", Size: 99999},
			{Language: "Rust", Size: 1},
		}
		percs := stats.getLanguagePercentages()
		assert.NotContains(t, percs, "Rust")
		assert.Contains(t, percs, "other")
		// The "Go" share plus the "other" share must sum to 100.
		assert.InDelta(t, 100.0, sumPercentages(percs), 0.1)
	})

	t.Run("AllBelowThreshold", func(t *testing.T) {
		// When every listed language is below the threshold, the only key in the
		// result is "other", which is a single bucket summing the small shares.
		stats := LanguageStatList{
			{Language: "Go", Size: 1},
			{Language: "Rust", Size: 1},
			{Language: "Huge", Size: 100000},
		}
		percs := stats.getLanguagePercentages()
		assert.NotContains(t, percs, "Go")
		assert.NotContains(t, percs, "Rust")
		assert.Contains(t, percs, "Huge")
		assert.InDelta(t, 100.0, sumPercentages(percs), 0.1)
	})

	t.Run("SumsToTarget", func(t *testing.T) {
		// Realistic distribution: percentages must always sum to ~100.
		stats := LanguageStatList{
			{Language: "Go", Size: 50000},
			{Language: "JavaScript", Size: 25000},
			{Language: "HTML", Size: 12000},
			{Language: "CSS", Size: 8000},
			{Language: "Shell", Size: 3000},
			{Language: "Makefile", Size: 2000},
		}
		percs := stats.getLanguagePercentages()
		assert.InDelta(t, 100.0, sumPercentages(percs), 0.1)
		// Values are rounded to a single decimal place.
		for k, v := range percs {
			_, frac := math.Modf(float64(v))
			assert.Equal(t, 0.0, math.Round(frac*10)/10, "key %s has value with > 1 decimal: %v", k, v)
		}
	})

	t.Run("ZeroTotal", func(t *testing.T) {
		// A list of stats with zero total size must produce an empty map and not
		// divide by zero.
		stats := LanguageStatList{
			{Language: "Go", Size: 0},
			{Language: "Rust", Size: 0},
		}
		percs := stats.getLanguagePercentages()
		assert.Empty(t, percs)
	})
}
