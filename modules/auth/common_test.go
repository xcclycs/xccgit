// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnmarshalGroupTeamMapping(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		expected map[string]map[string][]string
		wantErr  bool
	}{
		{
			name:     "empty string",
			raw:      "",
			expected: map[string]map[string][]string{},
			wantErr:  false,
		},
		{
			name:     "empty object",
			raw:      "{}",
			expected: map[string]map[string][]string{},
			wantErr:  false,
		},
		{
			name: "valid mapping",
			raw: `{
				"group1": {
					"org1": ["team1", "team2"]
				}
			}`,
			expected: map[string]map[string][]string{
				"group1": {
					"org1": {"team1", "team2"},
				},
			},
			wantErr: false,
		},
		{
			name: "multiple groups and orgs",
			raw: `{
				"group1": {
					"org1": ["team1"],
					"org2": ["team2", "team3"]
				},
				"group2": {
					"org3": ["team4"]
				}
			}`,
			expected: map[string]map[string][]string{
				"group1": {
					"org1": {"team1"},
					"org2": {"team2", "team3"},
				},
				"group2": {
					"org3": {"team4"},
				},
			},
			wantErr: false,
		},
		{
			name:     "invalid json",
			raw:      `{"group1": {"org1": [invalid]}}`,
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "malformed json",
			raw:      `{`,
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := UnmarshalGroupTeamMapping(tt.raw)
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