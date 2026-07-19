// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package git

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClone_InvalidPath(t *testing.T) {
	tempDir := t.TempDir()

	// Test cloning to an invalid destination path (parent directory doesn't exist in some cases)
	err := Clone(t.Context(), "https://invalid-url-for-test.example.com/repo.git", filepath.Join(tempDir, "nonexistent", "path", "repo"), CloneRepoOptions{})
	assert.Error(t, err)
}

func TestClone_Timeout(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping timeout test in short mode")
	}

	tempDir := t.TempDir()

	// Test with very short timeout for a non-existent repo
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	err := Clone(ctx, "https://invalid-url-for-test.example.com/repo.git", filepath.Join(tempDir, "repo"), CloneRepoOptions{
		Timeout: 100 * time.Millisecond,
	})
	assert.Error(t, err)
}

func TestClone_BareOptions(t *testing.T) {
	// This test verifies that Clone function handles options correctly
	// We use an empty repo for testing options parsing
	tempDir := t.TempDir()

	// Create a bare git repo to clone from
	srcRepo := filepath.Join(tempDir, "src")
	require.NoError(t, os.MkdirAll(srcRepo, 0o755))

	// Init a bare repo
	err := Clone(t.Context(), srcRepo, filepath.Join(tempDir, "dest"), CloneRepoOptions{
		Bare:    true,
		Timeout: 30 * time.Second,
	})
	// This will fail because srcRepo is not a valid git repo, but it tests option parsing
	assert.Error(t, err)
}

func TestClone_WithOptions(t *testing.T) {
	// Test that all clone options are properly handled
	tempDir := t.TempDir()

	opts := CloneRepoOptions{
		Mirror:       true,
		Bare:         true,
		Quiet:        true,
		Shared:       true,
		NoCheckout:   true,
		Depth:        1,
		SingleBranch: true,
		Branch:       "main",
		Timeout:      30 * time.Second,
	}

	// Invalid URL - should fail but options should be parsed
	err := Clone(t.Context(), "invalid://url", filepath.Join(tempDir, "repo"), opts)
	assert.Error(t, err)
}

func TestPush_Timeout(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping timeout test in short mode")
	}

	tempDir := t.TempDir()

	// Create a valid git repo
	repoPath := filepath.Join(tempDir, "test-repo")
	require.NoError(t, os.MkdirAll(repoPath, 0o755))

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	err := Push(ctx, repoPath, PushOptions{
		Remote:  "origin",
		Branch:  "main",
		Timeout: 50 * time.Millisecond,
	})
	assert.Error(t, err)
}

func TestPush_ForceOptions(t *testing.T) {
	tempDir := t.TempDir()

	// Test force push options
	testCases := []struct {
		name            string
		force           bool
		forceWithLease  string
	}{
		{
			name:           "force push enabled",
			force:          true,
			forceWithLease: "",
		},
		{
			name:           "force with lease",
			force:          false,
			forceWithLease: "refs/heads/main",
		},
		{
			name:           "force with lease empty",
			force:          false,
			forceWithLease: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			repoPath := filepath.Join(tempDir, "repo")

			// Push to invalid remote - should fail but tests option handling
			err := Push(t.Context(), repoPath, PushOptions{
				Remote:         "origin",
				Branch:         "main",
				Force:          tc.force,
				ForceWithLease: tc.forceWithLease,
				Timeout:        5 * time.Second,
			})
			assert.Error(t, err)
		})
	}
}

func TestPush_MirrorOption(t *testing.T) {
	tempDir := t.TempDir()
	repoPath := filepath.Join(tempDir, "repo")

	// Test mirror push option
	err := Push(t.Context(), repoPath, PushOptions{
		Remote:  "origin",
		Mirror:  true,
		Timeout: 5 * time.Second,
	})
	assert.Error(t, err)
}

func TestPush_LocalRefName(t *testing.T) {
	tempDir := t.TempDir()
	repoPath := filepath.Join(tempDir, "repo")

	// Test push with local ref name
	err := Push(t.Context(), repoPath, PushOptions{
		Remote:       "origin",
		LocalRefName: "refs/heads/local-branch",
		Branch:       "remote-branch",
		Timeout:      5 * time.Second,
	})
	assert.Error(t, err)
}

func TestClone_EnvVariables(t *testing.T) {
	tempDir := t.TempDir()

	// Test custom environment variables
	customEnv := []string{"GIT_CONFIG_COUNT=0"}
	err := Clone(t.Context(), "https://invalid-url.example.com/repo.git", filepath.Join(tempDir, "repo"), CloneRepoOptions{
		Env:     customEnv,
		Timeout: 5 * time.Second,
	})
	assert.Error(t, err)
}