// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSanitizeURL covers the contract used by every mirror, migration, and
// clone-addr code path that displays a remote address back to a user.
// The function must always strip userinfo so credentials embedded in clone
// URLs are never rendered in templates or returned through the API.
func TestSanitizeURL(t *testing.T) {
	t.Run("strips userinfo from http URL", func(t *testing.T) {
		out, err := SanitizeURL("http://user:secret@example.com/owner/repo.git")
		require.NoError(t, err)
		assert.Equal(t, "http://example.com/owner/repo.git", out)
		assert.NotContains(t, out, "user")
		assert.NotContains(t, out, "secret")
	})

	t.Run("strips userinfo from https URL with port", func(t *testing.T) {
		out, err := SanitizeURL("https://token:x-oauth-basic@github.com:443/owner/repo.git")
		require.NoError(t, err)
		assert.Equal(t, "https://github.com:443/owner/repo.git", out)
		assert.NotContains(t, out, "token")
		assert.NotContains(t, out, "x-oauth-basic")
	})

	t.Run("URL without userinfo is returned unchanged", func(t *testing.T) {
		out, err := SanitizeURL("https://git.example.com/owner/repo.git")
		require.NoError(t, err)
		assert.Equal(t, "https://git.example.com/owner/repo.git", out)
	})

	t.Run("file:// URL is preserved without userinfo", func(t *testing.T) {
		out, err := SanitizeURL("file:///srv/git/repo.git")
		require.NoError(t, err)
		assert.Equal(t, "file:///srv/git/repo.git", out)
	})

	t.Run("git:// URL is preserved", func(t *testing.T) {
		out, err := SanitizeURL("git://git.example.com/owner/repo.git")
		require.NoError(t, err)
		assert.Equal(t, "git://git.example.com/owner/repo.git", out)
	})

	t.Run("ssh-style URL passes through unchanged", func(t *testing.T) {
		// ssh://user@host:22/path is a valid url.Parse value; SanitizeURL
		// only strips User, so the result should be deterministic and
		// free of the embedded username.
		out, err := SanitizeURL("ssh://git@git.example.com:22/owner/repo.git")
		require.NoError(t, err)
		assert.Equal(t, "ssh://git.example.com:22/owner/repo.git", out)
	})

	t.Run("invalid URL returns parse error", func(t *testing.T) {
		// A control character in the URL is rejected by net/url.
		_, err := SanitizeURL("http://example.com/\x00bad")
		assert.Error(t, err)
	})

	t.Run("URL containing encoded credentials still loses userinfo", func(t *testing.T) {
		// %40 is the percent-encoded '@'. The parser should still identify
		// the userinfo component and drop it.
		out, err := SanitizeURL("https://user%40domain:p%40ss@example.com/repo.git")
		require.NoError(t, err)
		parsed, perr := url.Parse(out)
		require.NoError(t, perr)
		assert.Nil(t, parsed.User, "Userinfo must be removed regardless of encoding")
		assert.True(t, strings.HasPrefix(out, "https://example.com/"))
	})

	t.Run("empty URL returns empty without error", func(t *testing.T) {
		out, err := SanitizeURL("")
		require.NoError(t, err)
		assert.Equal(t, "", out)
	})
}
