// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestArgsSet(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		checkArgs   []string
		wantErr     bool
		errContains string
	}{
		{
			name:      "single arg set",
			args:      []string{"--username", "testuser"},
			checkArgs: []string{"username"},
			wantErr:   false,
		},
		{
			name:        "single arg not set",
			args:        []string{},
			checkArgs:   []string{"username"},
			wantErr:     true,
			errContains: "username is not set",
		},
		{
			name:      "multiple args all set",
			args:      []string{"--username", "testuser", "--password", "testpass"},
			checkArgs: []string{"username", "password"},
			wantErr:   false,
		},
		{
			name:        "multiple args one not set",
			args:        []string{"--username", "testuser"},
			checkArgs:   []string{"username", "password"},
			wantErr:     true,
			errContains: "password is not set",
		},
		{
			name:      "empty check args",
			args:      []string{},
			checkArgs: []string{},
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &cli.Command{
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "username"},
					&cli.StringFlag{Name: "password"},
				},
			}

			// Parse args
			err := app.Run(t.Context(), tt.args)
			require.NoError(t, err)

			err = argsSet(app, tt.checkArgs...)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGlobalBool(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		flagName string
		expected bool
	}{
		{
			name:     "flag set true",
			args:     []string{"--quiet"},
			flagName: "quiet",
			expected: true,
		},
		{
			name:     "flag not set",
			args:     []string{},
			flagName: "quiet",
			expected: false,
		},
		{
			name:     "flag set false",
			args:     []string{"--quiet=false"},
			flagName: "quiet",
			expected: false,
		},
		{
			name:     "debug flag set",
			args:     []string{"--debug"},
			flagName: "debug",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &cli.Command{
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "quiet"},
					&cli.BoolFlag{Name: "debug"},
				},
			}

			err := app.Run(t.Context(), tt.args)
			require.NoError(t, err)

			result := globalBool(app, tt.flagName)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsValidDefaultSubCommand(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		expectedCmd   string
		expectedValid bool
	}{
		{
			name:          "empty args",
			args:          []string{},
			expectedCmd:   "",
			expectedValid: true,
		},
		{
			name:          "valid command",
			args:          []string{"web"},
			expectedCmd:   "web",
			expectedValid: false,
		},
		{
			name:          "invalid command",
			args:          []string{"bad-cmd"},
			expectedCmd:   "bad-cmd",
			expectedValid: false,
		},
		{
			name:          "help command",
			args:          []string{"help"},
			expectedCmd:   "help",
			expectedValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &cli.Command{}
			err := app.Run(t.Context(), tt.args)
			require.NoError(t, err)

			cmd, valid := isValidDefaultSubCommand(app)
			assert.Equal(t, tt.expectedCmd, cmd)
			assert.Equal(t, tt.expectedValid, valid)
		})
	}
}

func TestFailFunction(t *testing.T) {
	tests := []struct {
		name          string
		userMessage   string
		logMsgFmt     string
		args          []any
		expectUserMsg bool
		expectLogMsg  bool
	}{
		{
			name:          "both messages",
			userMessage:   "User error message",
			logMsgFmt:     "Log message: %s",
			args:          []any{"details"},
			expectUserMsg: true,
			expectLogMsg:  true,
		},
		{
			name:          "only user message",
			userMessage:   "User error only",
			logMsgFmt:     "",
			args:          []any{},
			expectUserMsg: true,
			expectLogMsg:  false,
		},
		{
			name:          "empty user message",
			userMessage:   "",
			logMsgFmt:     "Log only",
			args:          []any{},
			expectUserMsg: true, // Should show default message
			expectLogMsg:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := fail(t.Context(), tt.userMessage, tt.logMsgFmt, tt.args...)
			assert.Error(t, err)

			// Check that it's a cli.Exit error
			exitErr, ok := err.(interface{ ExitCode() int })
			assert.True(t, ok)
			assert.Equal(t, 1, exitErr.ExitCode())
		})
	}
}
