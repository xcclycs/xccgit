// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPathEscapeSegments_Extended(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty", "", ""},
		{"single segment", "foo", "foo"},
		{"multiple segments", "foo/bar/baz", "foo/bar/baz"},
		{"leading slash", "/foo/bar", "/foo/bar"},
		{"trailing slash", "foo/bar/", "foo/bar/"},
		{"special chars in segment", "foo bar/baz qux", "foo%20bar/baz%20qux"},
		{"percent encoded already", "foo%2Fbar", "foo%252Fbar"},
		{"unicode chars", "fòo/bàr", "f%C3%B2o/b%C3%A0r"},
		{"spaces", "a b/c d", "a%20b/c%20d"},
		{"plus sign", "a+b/c+d", "a+b/c+d"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PathEscapeSegments(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSanitizeURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantURL string
		wantErr bool
	}{
		{
			name:    "URL without user info",
			input:   "https://github.com/go-gitea/gitea",
			wantURL: "https://github.com/go-gitea/gitea",
		},
		{
			name:    "URL with username",
			input:   "https://username@github.com/go-gitea/gitea",
			wantURL: "https://github.com/go-gitea/gitea",
		},
		{
			name:    "URL with username and password",
			input:   "https://username:password@github.com/go-gitea/gitea",
			wantURL: "https://github.com/go-gitea/gitea",
		},
		{
			name:    "URL with port",
			input:   "https://user:pass@github.com:8080/go-gitea/gitea",
			wantURL: "https://github.com:8080/go-gitea/gitea",
		},
		{
			name:    "SSH URL",
			input:   "ssh://git@github.com/go-gitea/gitea.git",
			wantURL: "ssh://github.com/go-gitea/gitea.git",
		},
		{
			name:    "URL with query and fragment",
			input:   "https://user:pass@github.com/repo?param=value#section",
			wantURL: "https://github.com/repo?param=value#section",
		},
		{
			name:    "invalid URL with bad escape",
			input:   "http://example.com/%zz",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := SanitizeURL(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantURL, result)
			}
		})
	}
}
