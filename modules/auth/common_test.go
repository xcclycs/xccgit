// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUnmarshalGroupTeamMapping_Empty tests unmarshaling empty string
func TestUnmarshalGroupTeamMapping_Empty(t *testing.T) {
	result, err := UnmarshalGroupTeamMapping("")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Empty(t, result)
}

// TestUnmarshalGroupTeamMapping_Valid tests unmarshaling valid JSON
func TestUnmarshalGroupTeamMapping_Valid(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected map[string]map[string][]string
	}{
		{
			name:     "empty object",
			input:    "{}",
			expected: map[string]map[string][]string{},
		},
		{
			name:  "single group with single team",
			input: `{"group1": {"org1": ["team1"]}}`,
			expected: map[string]map[string][]string{
				"group1": {"org1": {"team1"}},
			},
		},
		{
			name:  "single group with multiple teams",
			input: `{"group1": {"org1": ["team1", "team2"]}}`,
			expected: map[string]map[string][]string{
				"group1": {"org1": {"team1", "team2"}},
			},
		},
		{
			name:  "multiple groups",
			input: `{"group1": {"org1": ["team1"]}, "group2": {"org2": ["team2"]}}`,
			expected: map[string]map[string][]string{
				"group1": {"org1": {"team1"}},
				"group2": {"org2": {"team2"}},
			},
		},
		{
			name:  "group with multiple orgs",
			input: `{"group1": {"org1": ["team1"], "org2": ["team2"]}}`,
			expected: map[string]map[string][]string{
				"group1": {"org1": {"team1"}, "org2": {"team2"}},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := UnmarshalGroupTeamMapping(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestUnmarshalGroupTeamMapping_Invalid tests unmarshaling invalid JSON
func TestUnmarshalGroupTeamMapping_Invalid(t *testing.T) {
	invalidInputs := []string{
		"not json",
		`{"incomplete": `,
		`{"group": "not_an_object"}`,
		`{"group": {"org": "not_an_array"}}`,
		`[]`,
		`null`,
		`123`,
		`"string"`,
	}

	for _, input := range invalidInputs {
		t.Run(input, func(t *testing.T) {
			result, err := UnmarshalGroupTeamMapping(input)
			assert.Error(t, err)
			assert.Nil(t, result)
		})
	}
}

// TestUnmarshalGroupTeamMapping_ComplexValid tests complex but valid mappings
func TestUnmarshalGroupTeamMapping_ComplexValid(t *testing.T) {
	input := `{
		"developers": {
			"gitea": ["core", "docs", "ui"],
			"other-org": ["team-a", "team-b"]
		},
		"admins": {
			"gitea": ["owners"]
		},
		"external": {
			"external-org": ["contributors"]
		}
	}`

	result, err := UnmarshalGroupTeamMapping(input)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Verify structure
	assert.Contains(t, result, "developers")
	assert.Contains(t, result, "admins")
	assert.Contains(t, result, "external")

	assert.Contains(t, result["developers"], "gitea")
	assert.Contains(t, result["developers"]["gitea"], "core")
	assert.Contains(t, result["developers"]["gitea"], "docs")
	assert.Contains(t, result["developers"]["gitea"], "ui")
}

// TestUnmarshalGroupTeamMapping_EmptyValues tests handling of empty arrays
func TestUnmarshalGroupTeamMapping_EmptyValues(t *testing.T) {
	input := `{"group1": {"org1": []}}`

	result, err := UnmarshalGroupTeamMapping(input)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Contains(t, result, "group1")
	assert.Contains(t, result["group1"], "org1")
	assert.Empty(t, result["group1"]["org1"])
}

// TestUnmarshalGroupTeamMapping_SpecialCharacters tests handling of special characters in names
func TestUnmarshalGroupTeamMapping_SpecialCharacters(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{
			name:  "hyphen in names",
			input: `{"my-group": {"my-org": ["my-team"]}}`,
		},
		{
			name:  "underscore in names",
			input: `{"my_group": {"my_org": ["my_team"]}}`,
		},
		{
			name:  "numbers in names",
			input: `{"group123": {"org456": ["team789"]}}`,
		},
		{
			name:  "mixed case",
			input: `{"MyGroup": {"MyOrg": ["MyTeam"]}}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := UnmarshalGroupTeamMapping(tc.input)
			require.NoError(t, err)
			assert.NotNil(t, result)
		})
	}
}

// TestUnmarshalGroupTeamMapping_Whitespace tests handling of whitespace
func TestUnmarshalGroupTeamMapping_Whitespace(t *testing.T) {
	inputs := []string{
		`{"group": {"org": ["team"]}}`,
		`{ "group": {"org": ["team"]} }`,
		`{
			"group": {
				"org": ["team"]
			}
		}`,
		`{"group":{"org":["team"]}}`,
	}

	for i, input := range inputs {
		t.Run(string(rune(i)), func(t *testing.T) {
			result, err := UnmarshalGroupTeamMapping(input)
			require.NoError(t, err)
			assert.NotNil(t, result)
			assert.Contains(t, result, "group")
		})
	}
}

// TestUnmarshalGroupTeamMapping_EscapedCharacters tests handling of escaped characters
func TestUnmarshalGroupTeamMapping_EscapedCharacters(t *testing.T) {
	input := `{"group\"name": {"org\"name": ["team\"name"]}}`

	result, err := UnmarshalGroupTeamMapping(input)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Contains(t, result, `group"name`)
}

// TestUnmarshalGroupTeamMapping_Unicode tests handling of unicode characters
func TestUnmarshalGroupTeamMapping_Unicode(t *testing.T) {
	input := `{"组": {"组织": ["团队"]}}`

	result, err := UnmarshalGroupTeamMapping(input)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Contains(t, result, "组")
}
