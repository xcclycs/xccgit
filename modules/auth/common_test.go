// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnmarshalGroupTeamMapping(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantErr  bool
		expected map[string]map[string][]string
	}{
		{
			name:     "empty string returns empty map",
			input:    "",
			wantErr:  false,
			expected: map[string]map[string][]string{},
		},
		{
			name:     "empty JSON object",
			input:    "{}",
			wantErr:  false,
			expected: map[string]map[string][]string{},
		},
		{
			name:    "valid simple mapping",
			input:   `{"org1":{"team1":["user1","user2"]}}`,
			wantErr: false,
			expected: map[string]map[string][]string{
				"org1": {
					"team1": {"user1", "user2"},
				},
			},
		},
		{
			name:    "valid complex mapping",
			input:   `{"org1":{"team1":["user1","user2"],"team2":["user3"]},"org2":{"team3":["user4","user5"]}}`,
			wantErr: false,
			expected: map[string]map[string][]string{
				"org1": {
					"team1": {"user1", "user2"},
					"team2": {"user3"},
				},
				"org2": {
					"team3": {"user4", "user5"},
				},
			},
		},
		{
			name:    "invalid JSON",
			input:   `{invalid`,
			wantErr: true,
		},
		{
			name:    "invalid structure - array at top level",
			input:   `["not","an","object"]`,
			wantErr: true,
		},
		{
			name:    "empty team member list",
			input:   `{"org1":{"team1":[]}}`,
			wantErr: false,
			expected: map[string]map[string][]string{
				"org1": {
					"team1": {},
				},
			},
		},
		{
			name:    "whitespace in JSON",
			input:   `{"org1": {"team1": ["user1", "user2"]}}`,
			wantErr: false,
			expected: map[string]map[string][]string{
				"org1": {
					"team1": {"user1", "user2"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := UnmarshalGroupTeamMapping(tt.input)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestUnmarshalGroupTeamMapping_EdgeCases(t *testing.T) {
	t.Run("null JSON value", func(t *testing.T) {
		result, err := UnmarshalGroupTeamMapping("null")
		// null should result in nil map
		assert.NoError(t, err)
		assert.Nil(t, result)
	})

	t.Run("deeply nested structure", func(t *testing.T) {
		input := `{"org1":{"team1":["a","b","c","d","e"]}}`
		result, err := UnmarshalGroupTeamMapping(input)
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Len(t, result["org1"]["team1"], 5)
	})

	t.Run("special characters in team names", func(t *testing.T) {
		input := `{"org-1":{"team_1":["user@example.com"]}}`
		result, err := UnmarshalGroupTeamMapping(input)
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, []string{"user@example.com"}, result["org-1"]["team_1"])
	})

	t.Run("unicode in organization name", func(t *testing.T) {
		input := `{"组织":{"团队":["用户"]}}`
		result, err := UnmarshalGroupTeamMapping(input)
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, []string{"用户"}, result["组织"]["团队"])
	})
}

func TestUnmarshalGroupTeamMapping_ConcurrentAccess(t *testing.T) {
	// This test ensures the function is safe for concurrent use
	const workers = 10
	done := make(chan bool, workers)

	for i := 0; i < workers; i++ {
		go func() {
			input := `{"org1":{"team1":["user1"]}}`
			result, err := UnmarshalGroupTeamMapping(input)
			assert.NoError(t, err)
			assert.NotNil(t, result)
			done <- true
		}()
	}

	for i := 0; i < workers; i++ {
		assert.True(t, <-done, "worker should complete successfully")
	}
}
