// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSanitizeURL(t *testing.T) {
	t.Run("strips userinfo from http URL", func(t *testing.T) {
		out, err := SanitizeURL("https://admin:secret@example.com/path?x=1")
		assert.NoError(t, err)
		assert.Equal(t, "https://example.com/path?x=1", out)
	})

	t.Run("strips username-only userinfo", func(t *testing.T) {
		out, err := SanitizeURL("ssh://git@github.com/gitea/gitea.git")
		assert.NoError(t, err)
		assert.Equal(t, "ssh://github.com/gitea/gitea.git", out)
	})

	t.Run("leaves URL without userinfo untouched", func(t *testing.T) {
		in := "https://example.com/path#anchor"
		out, err := SanitizeURL(in)
		assert.NoError(t, err)
		assert.Equal(t, in, out)
	})

	t.Run("empty URL still parses cleanly", func(t *testing.T) {
		out, err := SanitizeURL("")
		assert.NoError(t, err)
		assert.Equal(t, "", out)
	})

	t.Run("rejects malformed URL", func(t *testing.T) {
		_, err := SanitizeURL("://no-scheme")
		assert.Error(t, err)
	})

	t.Run("preserves port while stripping userinfo", func(t *testing.T) {
		out, err := SanitizeURL("http://user:pass@host:8080/")
		assert.NoError(t, err)
		assert.Equal(t, "http://host:8080/", out)
	})
}
