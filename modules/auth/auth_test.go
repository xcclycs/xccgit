// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnmarshalGroupTeamMapping(t *testing.T) {
	t.Run("empty string returns empty map", func(t *testing.T) {
		result, err := UnmarshalGroupTeamMapping("")
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Empty(t, result)
	})

	t.Run("valid mapping", func(t *testing.T) {
		input := `{
			"group1": {"teamA": ["user1", "user2"], "teamB": ["user3"]},
			"group2": {"teamC": []}
		}`
		result, err := UnmarshalGroupTeamMapping(input)
		assert.NoError(t, err)
		assert.Equal(t, map[string]map[string][]string{
			"group1": {
				"teamA": {"user1", "user2"},
				"teamB": {"user3"},
			},
			"group2": {
				"teamC": {},
			},
		}, result)
	})

	t.Run("empty object", func(t *testing.T) {
		result, err := UnmarshalGroupTeamMapping("{}")
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Empty(t, result)
	})

	t.Run("invalid json", func(t *testing.T) {
		result, err := UnmarshalGroupTeamMapping("not json")
		assert.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("wrong type array", func(t *testing.T) {
		result, err := UnmarshalGroupTeamMapping(`["a", "b"]`)
		assert.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("nested wrong type", func(t *testing.T) {
		result, err := UnmarshalGroupTeamMapping(`{"g": {"t": "not array"}}`)
		assert.Error(t, err)
		assert.Nil(t, result)
	})
}
