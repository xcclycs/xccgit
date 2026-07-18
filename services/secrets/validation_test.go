// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package secrets

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateName(t *testing.T) {
	cases := []struct {
		name  string
		valid bool
	}{
		// Valid names
		{"FOO", true},
		{"FOO1_BAR2", true},
		{"_FOO", true}, // really? why support this
		{"A", true},
		{"Z_9", true},
		{"MY_SECRET_123", true},
		{"SECRET_NAME", true},

		// Invalid: starts with number
		{"1FOO", false},
		{"2_BAR", false},
		{"9SECRET", false},

		// Invalid: contains forbidden prefixes (case-insensitive)
		{"giteA_xx", false},
		{"githuB_xx", false},
		{"GITEA_SECRET", false},
		{"GITHUB_TOKEN", false},
		{"Gitea_Test", false},

		// Invalid: reserved name (case-insensitive)
		{"cI", false},
		{"CI", false},
		{"Ci", false},

		// Invalid: contains lowercase letters
		{"foo", false},
		{"Foo_Bar", false},
		{"SECRET_name", false},

		// Invalid: contains special characters
		{"FOO-BAR", false},
		{"FOO.BAR", false},
		{"FOO@BAR", false},
		{"FOO BAR", false},
		{"FOO$BAR", false},

		// Invalid: empty string
		{"", false},

		// Invalid: only underscores
		{"_", false},
		{"__", false},
		{"___", false},

		// Edge case: maximum reasonable length
		{"VERY_LONG_SECRET_NAME_THAT_SHOULD_BE_VALID_1234567890", true},

		// Edge case: numbers at end
		{"SECRET123", true},
		{"SECRET_1", true},

		// Edge case: multiple underscores
		{"SECRET__NAME", true},
		{"A___B___C", true},
	}
	for _, c := range cases {
		err := ValidateName(c.name)
		assert.Equal(t, c.valid, err == nil, "ValidateName(%q)", c.name)
	}
}
