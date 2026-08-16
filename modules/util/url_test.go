// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSanitizeURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "plain https URL",
			input: "https://example.com/repo.git",
			want:  "https://example.com/repo.git",
		},
		{
			name:  "URL with username",
			input: "https://user@example.com/repo.git",
			want:  "https://example.com/repo.git",
		},
		{
			name:  "URL with username and password",
			input: "https://user:pass@example.com/repo.git",
			want:  "https://example.com/repo.git",
		},
		{
			name:  "URL with password only (unusual but possible)",
			input: "https://:pass@example.com/repo.git",
			want:  "https://example.com/repo.git",
		},
		{
			name:  "URL with port and userinfo",
			input: "https://user:token@git.example.com:8443/owner/repo",
			want:  "https://git.example.com:8443/owner/repo",
		},
		{
			name:  "SSH URL",
			input: "ssh://git@example.com/owner/repo.git",
			want:  "ssh://example.com/owner/repo.git",
		},
		{
			name:  "URL with query and fragment",
			input: "https://user@example.com/repo.git?token=secret#issue",
			want:  "https://example.com/repo.git?token=secret#issue",
		},
		{
			name:  "URL without userinfo keeps other components",
			input: "https://example.com:8080/owner/repo?ref=main",
			want:  "https://example.com:8080/owner/repo?ref=main",
		},
		{
			name:  "URL with special chars in userinfo",
			input: "https://user%40domain.com:p%40ss@example.com/repo",
			want:  "https://example.com/repo",
		},
		{
			name:  "git+ssh scheme with userinfo",
			input: "git+ssh://user:key@git.example.com/repo",
			want:  "git+ssh://git.example.com/repo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SanitizeURL(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
