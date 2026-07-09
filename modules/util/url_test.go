// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSanitizeURL covers the URL sanitization helper that strips userinfo from
// arbitrary URL strings. It is on the boundary between user input and stored
// configuration (mirror URLs, webhook targets, repository migration sources),
// so any regression here risks leaking credentials into logs or the database.
func TestSanitizeURL(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "removes-username-only",
			input: "https://user@example.com/path",
			want:  "https://example.com/path",
		},
		{
			name:  "removes-username-and-password",
			input: "https://user:secret@example.com/path",
			want:  "https://example.com/path",
		},
		{
			name:  "preserves-no-credentials",
			input: "https://example.com/path",
			want:  "https://example.com/path",
		},
		{
			name:  "preserves-query-and-fragment",
			input: "https://user:pw@example.com/path?x=1#frag",
			want:  "https://example.com/path?x=1#frag",
		},
		{
			name:  "preserves-non-http-scheme",
			input: "ssh://user@host.example.com:22/repo.git",
			want:  "ssh://host.example.com:22/repo.git",
		},
		{
			name:    "invalid-url-returns-error",
			input:   "://no-scheme",
			wantErr: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := SanitizeURL(c.input)
			if c.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}
