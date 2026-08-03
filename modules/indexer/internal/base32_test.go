// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBase36(t *testing.T) {
	cases := []struct {
		input    int64
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{9, "9"},
		{10, "a"},
		{35, "z"},
		{36, "10"},
		{37, "11"},
		{100, "2s"},
		{1295, "zz"},
		{1296, "100"},
		{100000, "255s"},
		{123456789, "21i3v9"},
		{9223372036854775807, "1y2p0ij32e8e7"},
	}

	for _, tc := range cases {
		assert.Equal(t, tc.expected, Base36(tc.input), "input=%d", tc.input)
	}
}

func TestParseBase36(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected int64
		wantErr  bool
	}{
		{"zero", "0", 0, false},
		{"one", "1", 1, false},
		{"nine", "9", 9, false},
		{"ten lowercase", "a", 10, false},
		{"ten uppercase", "A", 10, false},
		{"thirty-five lowercase", "z", 35, false},
		{"thirty-five uppercase", "Z", 35, false},
		{"thirty-six", "10", 36, false},
		{"thirty-seven", "11", 37, false},
		{"hundred", "2s", 100, false},
		{"hundred uppercase", "2S", 100, false},
		{"max two-digit", "zz", 1295, false},
		{"min three-digit", "100", 1296, false},
		{"large num", "21i3v9", 123456789, false},
		{"max int64", "1y2p0ij32e8e7", 9223372036854775807, false},
		{"empty string", "", 0, true},
		{"invalid char dot", "1.2", 0, true},
		{"invalid char dash", "1-2", 0, true},
		{"invalid char space", "1 2", 0, true},
		{"invalid char special", "1@2", 0, true},
		{"overflow", "8000000000000000", 0, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseBase36(tc.input)
			if tc.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "invalid base36 integer")
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestBase36Roundtrip(t *testing.T) {
	values := []int64{
		0, 1, 9, 10, 35, 36, 100, 1000, 12345,
		100000, 123456789, 987654321,
		1<<32 - 1, 1 << 40, 9223372036854775807,
	}

	for _, v := range values {
		encoded := Base36(v)
		decoded, err := ParseBase36(encoded)
		assert.NoError(t, err, "roundtrip failed for %d (encoded=%q)", v, encoded)
		assert.Equal(t, v, decoded, "roundtrip mismatch: input=%d, encoded=%q, decoded=%d", v, encoded, decoded)
	}
}

func TestParseBase36_LeadingZeros(t *testing.T) {
	got, err := ParseBase36("0000042")
	assert.NoError(t, err)
	assert.Equal(t, int64(146), got) // 4*36 + 2 = 146
}
