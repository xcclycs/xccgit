// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package label

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeColor(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
		hasError bool
	}{
		{
			name:     "6-char hex with hash",
			input:    "#123456",
			expected: "#123456",
			hasError: false,
		},
		{
			name:     "3-char hex with hash",
			input:    "#abc",
			expected: "#aabbcc",
			hasError: false,
		},
		{
			name:     "6-char hex without hash",
			input:    "123456",
			expected: "#123456",
			hasError: false,
		},
		{
			name:     "3-char hex without hash",
			input:    "abc",
			expected: "#aabbcc",
			hasError: false,
		},
		{
			name:     "uppercase with hash",
			input:    "#ABCDEF",
			expected: "#abcdef",
			hasError: false,
		},
		{
			name:     "uppercase without hash",
			input:    "ABC",
			expected: "#aabbcc",
			hasError: false,
		},
		{
			name:     "with whitespace",
			input:    "  #123  ",
			expected: "#112233",
			hasError: false,
		},
		{
			name:     "invalid color",
			input:    "invalid",
			expected: "",
			hasError: true,
		},
		{
			name:     "invalid length",
			input:    "#12345",
			expected: "",
			hasError: true,
		},
		{
			name:     "invalid characters",
			input:    "#gggggg",
			expected: "",
			hasError: true,
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
			hasError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NormalizeColor(tc.input)
			if tc.hasError {
				assert.Error(t, err)
				assert.Empty(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, result)
			}
		})
	}
}