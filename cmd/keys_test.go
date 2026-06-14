// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestRunKeysValidation(t *testing.T) {
	testCases := []struct {
		name        string
		username    string
		expected    string
		keyType     string
		content     string
		expectError bool
	}{
		{
			name:        "missing username",
			username:    "",
			expected:    "git",
			keyType:     "ssh-rsa",
			content:     "AAAAB3NzaC1yc2EAAAADAQABAAABAQ",
			expectError: true,
		},
		{
			name:        "username mismatch",
			username:    "otheruser",
			expected:    "git",
			keyType:     "ssh-rsa",
			content:     "AAAAB3NzaC1yc2EAAAADAQABAAABAQ",
			expectError: false,
		},
		{
			name:        "username matches",
			username:    "git",
			expected:    "git",
			keyType:     "ssh-rsa",
			content:     "AAAAB3NzaC1yc2EAAAADAQABAAABAQ",
			expectError: false,
		},
		{
			name:        "missing key type",
			username:    "git",
			expected:    "git",
			keyType:     "",
			content:     "AAAAB3NzaC1yc2EAAAADAQABAAABAQ",
			expectError: true,
		},
		{
			name:        "missing key content",
			username:    "git",
			expected:    "git",
			keyType:     "ssh-rsa",
			content:     "",
			expectError: true,
		},
		{
			name:        "both type and content provided",
			username:    "git",
			expected:    "git",
			keyType:     "ssh-ed25519",
			content:     "AAAAC3NzaC1lZDI1NTE5AAAAIK",
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			app := cli.Command{}
			app.Set("username", tc.username)
			app.Set("expected", tc.expected)
			if tc.keyType != "" {
				app.Set("type", tc.keyType)
			}
			if tc.content != "" {
				app.Set("content", tc.content)
			}

			err := runKeys(context.Background(), &app)

			if tc.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestRunKeysEmptyUsername(t *testing.T) {
	app := cli.Command{}
	err := runKeys(context.Background(), &app)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, errors.New("No username provided")))
}

func TestRunKeysEmptyContent(t *testing.T) {
	app := cli.Command{}
	app.Set("username", "git")
	app.Set("expected", "git")
	err := runKeys(context.Background(), &app)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, errors.New("No key type and content provided")))
}