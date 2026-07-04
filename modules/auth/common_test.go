// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnmarshalGroupTeamMapping(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected map[string]map[string][]string
		hasError bool
	}{
		{
			name:     "empty string",
			input:    "",
			expected: map[string]map[string][]string{},
			hasError: false,
		},
		{
			name:     "null",
			input:    "null",
			expected: map[string]map[string][]string(nil),
			hasError: false,
		},
		{
			name:  "valid mapping",
			input: `{"group1":{"team1":["user1","user2"],"team2":["user3"]}}`,
			expected: map[string]map[string][]string{
				"group1": {
					"team1": {"user1", "user2"},
					"team2": {"user3"},
				},
			},
			hasError: false,
		},
		{
			name:  "multiple groups",
			input: `{"group1":{"team1":["user1"]},"group2":{"team2":["user2","user3"]}}`,
			expected: map[string]map[string][]string{
				"group1": {"team1": {"user1"}},
				"group2": {"team2": {"user2", "user3"}},
			},
			hasError: false,
		},
		{
			name:     "invalid json",
			input:    `{"group1":`,
			expected: nil,
			hasError: true,
		},
		{
			name:     "wrong type",
			input:    `"not a map"`,
			expected: nil,
			hasError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := UnmarshalGroupTeamMapping(tc.input)
			if tc.hasError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, result)
			}
		})
	}
}