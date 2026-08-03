// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPathEscapeSegments(t *testing.T) {
	cases := []struct {
		path     string
		expected string
	}{
		{"", ""},
		{"/", "/"},
		{"foo", "foo"},
		{"/foo", "/foo"},
		{"foo/bar", "foo/bar"},
		{"/foo/bar", "/foo/bar"},
		{"foo/bar/baz", "foo/bar/baz"},
		{"foo bar", "foo%20bar"},
		{"/foo bar/baz", "/foo%20bar/baz"},
		{"foo/bar baz", "foo/bar%20baz"},
		{"foo?bar", "foo%3Fbar"},
		{"/foo?bar/baz", "/foo%3Fbar/baz"},
		{"foo#bar", "foo%23bar"},
		{"/foo#bar/baz", "/foo%23bar/baz"},
		{"foo&bar", "foo%26bar"},
		{"foo=bar", "foo%3Dbar"},
		{"foo%bar", "foo%25bar"},
		{"héllo", "h%C3%A9llo"},
		{"/héllo/wörld", "/h%C3%A9llo/w%C3%B6rld"},
		{"路径/测试", "%E8%B7%AF%E5%BE%84/%E6%B5%8B%E8%AF%95"},
		{"foo//bar", "foo//bar"},
		{"///foo///bar///", "///foo///bar///"},
		{"./foo", "./foo"},
		{"../foo", "../foo"},
		{"foo/..", "foo/.."},
	}

	for _, tc := range cases {
		assert.Equal(t, tc.expected, PathEscapeSegments(tc.path), "path=%q", tc.path)
	}
}

func TestSanitizeURL(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
		wantErr  bool
	}{
		{
			name:     "http without user",
			input:    "http://example.com/path",
			expected: "http://example.com/path",
		},
		{
			name:     "https without user",
			input:    "https://example.com/path?query=1",
			expected: "https://example.com/path?query=1",
		},
		{
			name:     "strip username",
			input:    "http://user@example.com/path",
			expected: "http://example.com/path",
		},
		{
			name:     "strip username and password",
			input:    "https://user:pass@example.com/path",
			expected: "https://example.com/path",
		},
		{
			name:     "strip empty password",
			input:    "http://user:@example.com/path",
			expected: "http://example.com/path",
		},
		{
			name:     "strip password only",
			input:    "http://:pass@example.com/path",
			expected: "http://example.com/path",
		},
		{
			name:     "strip with port",
			input:    "https://user:pass@example.com:8443/api/v1",
			expected: "https://example.com:8443/api/v1",
		},
		{
			name:     "strip with fragment",
			input:    "http://user:pass@example.com/path#section",
			expected: "http://example.com/path#section",
		},
		{
			name:     "relative path unchanged",
			input:    "/relative/path",
			expected: "/relative/path",
		},
		{
			name:     "special chars in password",
			input:    "https://admin:p@ss:w0rd!@host.com/db",
			expected: "https://host.com/db",
		},
		{
			name:     "email-style userinfo",
			input:    "smtp://user%40domain:pass@smtp.example.com:587",
			expected: "smtp://smtp.example.com:587",
		},
		{
			name:    "invalid URL",
			input:   "http://%zz/invalid",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SanitizeURL(tc.input)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}
