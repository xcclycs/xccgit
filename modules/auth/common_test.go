// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnmarshalGroupTeamMapping(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]map[string][]string
		wantErr  bool
	}{
		{
			name:     "empty string",
			input:    "",
			expected: map[string]map[string][]string{},
			wantErr:  false,
		},
		{
			name:  "valid single group with single team and members",
			input: `{"group1": {"team1": ["user1", "user2"]}}`,
			expected: map[string]map[string][]string{
				"group1": {
					"team1": {"user1", "user2"},
				},
			},
			wantErr: false,
		},
		{
			name:  "valid multiple groups with multiple teams",
			input: `{"group1": {"team1": ["user1"], "team2": ["user2"]}, "group2": {"team3": ["user3", "user4"]}}`,
			expected: map[string]map[string][]string{
				"group1": {
					"team1": {"user1"},
					"team2": {"user2"},
				},
				"group2": {
					"team3": {"user3", "user4"},
				},
			},
			wantErr: false,
		},
		{
			name:     "team with empty member list",
			input:    `{"group1": {"team1": []}}`,
			expected: map[string]map[string][]string{"group1": {"team1": {}}},
			wantErr:  false,
		},
		{
			name:     "empty groups map",
			input:    `{}`,
			expected: map[string]map[string][]string{},
			wantErr:  false,
		},
		{
			name:    "invalid JSON",
			input:   `{invalid json}`,
			wantErr: true,
		},
		{
			name:    "wrong structure - array instead of object",
			input:   `[]`,
			wantErr: true,
		},
		{
			name:    "wrong structure - string value",
			input:   `{"group1": "not a map"}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := UnmarshalGroupTeamMapping(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}
