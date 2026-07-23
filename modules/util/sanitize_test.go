// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSanitizeErrorCredentialURLs(t *testing.T) {
	err := errors.New("error with https://a@b.com")
	se := SanitizeErrorCredentialURLs(err)
	assert.Equal(t, "error with https://"+userInfoPlaceholder+"@b.com", se.Error())
}

func TestSanitizeCredentialURLs(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{
			"https://github.com/go-gitea/test_repo.git",
			"https://github.com/go-gitea/test_repo.git",
		},
		{
			"https://mytoken@github.com/go-gitea/test_repo.git",
			"https://" + userInfoPlaceholder + "@github.com/go-gitea/test_repo.git",
		},
		{
			"https://user:password@github.com/go-gitea/test_repo.git",
			"https://" + userInfoPlaceholder + "@github.com/go-gitea/test_repo.git",
		},
		{
			"https://user:password@[::]/go-gitea/test_repo.git",
			"https://" + userInfoPlaceholder + "@[::]/go-gitea/test_repo.git",
		},
		{
			"https://user:password@[2001:db8::1]:8080/go-gitea/test_repo.git",
			"https://" + userInfoPlaceholder + "@[2001:db8::1]:8080/go-gitea/test_repo.git",
		},
		{
			"see https://u:p@[::1]/x and https://u2:p2@h2",
			"see https://" + userInfoPlaceholder + "@[::1]/x and https://" + userInfoPlaceholder + "@h2",
		},
		{
			"https://user:secret@[unclosed-ipv6",
			"https://user:secret@[unclosed-ipv6",
		},
		{
			"https://user:secret@[invalid-ipv6]",
			"https://user:secret@[invalid-ipv6]",
		},
		{
			"ftp://x@",
			"ftp://x@",
		},
		{
			"ftp://x/@",
			"ftp://x/@",
		},
		{
			"ftp://u@x/@", // test multiple @ chars
			"ftp://" + userInfoPlaceholder + "@x/@",
		},
		{
			"😊ftp://u@x😊", // test unicode
			"😊ftp://" + userInfoPlaceholder + "@x😊",
		},
		{
			"://@",
			"://@",
		},
		{
			"//u:p@h",
			"//" + userInfoPlaceholder + "@h",
		},
		{
			"s://u@h",
			"s://" + userInfoPlaceholder + "@h",
		},
		{
			"URLs in log https://u:b@h and https://u:b@h:80/, with https://h.com and u@h.com",
			"URLs in log https://" + userInfoPlaceholder + "@h and https://" + userInfoPlaceholder + "@h:80/, with https://h.com and u@h.com",
		},
		{
			"fatal: unable to look up username:token@github.com (port 9418)",
			"fatal: unable to look up " + userInfoPlaceholder + "@github.com (port 9418)",
		},
		{
			"git failed for user:token@github.com/go-gitea/test_repo.git",
			"git failed for " + userInfoPlaceholder + "@github.com/go-gitea/test_repo.git",
		},
		{
			// SSH-form git URL ("git@host:path") must not let a later credential URL through
			"failed remote git@github.com:foo, retried via https://user:tok@github.com/foo",
			"failed remote git@github.com:foo, retried via https://" + userInfoPlaceholder + "@github.com/foo",
		},
	}

	for n, c := range cases {
		result := SanitizeCredentialURLs(c.input)
		assert.Equal(t, c.expected, result, "case %d: error should match", n)
	}
}

func TestSanitizeCredentialURLs_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "no colon or at symbol",
			input:    "simple text",
			expected: "simple text",
		},
		{
			name:     "colon but no at symbol",
			input:    "https://example.com:8080",
			expected: "https://example.com:8080",
		},
		{
			name:     "at symbol but no colon",
			input:    "user@example.com",
			expected: "user@example.com",
		},
		{
			name:     "multiple URLs in text",
			input:    "Check https://user:pass1@host1 and https://admin:pass2@host2",
			expected: "Check https://" + userInfoPlaceholder + "@host1 and https://" + userInfoPlaceholder + "@host2",
		},
		{
			name:     "URL with special characters in password",
			input:    "https://user:p@ss:w0rd@example.com",
			expected: "https://" + userInfoPlaceholder + "@example.com",
		},
		{
			name:     "git protocol URL",
			input:    "git://user:pass@github.com/repo.git",
			expected: "git://" + userInfoPlaceholder + "@github.com/repo.git",
		},
		{
			name:     "ftp with credentials",
			input:    "ftp://admin:secret@ftp.example.com/file.txt",
			expected: "ftp://" + userInfoPlaceholder + "@ftp.example.com/file.txt",
		},
		{
			name:     "ssh-style git URL should not be sanitized",
			input:    "git@github.com:user/repo.git",
			expected: "git@github.com:user/repo.git",
		},
		{
			name:     "IPv4 with credentials",
			input:    "https://user:pass@192.168.1.1:8080",
			expected: "https://" + userInfoPlaceholder + "@192.168.1.1:8080",
		},
		{
			name:     "IPv6 with credentials",
			input:    "https://user:pass@[::1]:8080",
			expected: "https://" + userInfoPlaceholder + "@[::1]:8080",
		},
		{
			name:     "URL with port",
			input:    "https://admin:secret@host.com:443/path",
			expected: "https://" + userInfoPlaceholder + "@host.com:443/path",
		},
		{
			name:     "userinfo with only username",
			input:    "https://onlyuser@host.com/path",
			expected: "https://" + userInfoPlaceholder + "@host.com/path",
		},
		{
			name:     "multiple @ symbols in URL",
			input:    "https://user:p@ss@host.com/path",
			expected: "https://" + userInfoPlaceholder + "@host.com/path",
		},
		{
			name:     "consecutive special chars in userinfo",
			input:    "https://user:pass!@#$%@host.com",
			expected: "https://" + userInfoPlaceholder + "@host.com",
		},
		{
			name:     "nested braces should not confuse parser",
			input:    "text with {braces} https://user:pass@host.com more text",
			expected: "text with {braces} https://" + userInfoPlaceholder + "@host.com more text",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeCredentialURLs(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSanitizeErrorCredentialURLs_Wrapping(t *testing.T) {
	innerErr := errors.New("connection to https://admin:secret@database.internal failed")
	wrapped := SanitizeErrorCredentialURLs(innerErr)

	assert.Equal(t, "connection to https://"+userInfoPlaceholder+"@database.internal failed", wrapped.Error())
	assert.ErrorIs(t, wrapped, innerErr)
}

func TestSanitizeCredentialURLs_PercentEncoding(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "percent-encoded username",
			input:    "https://user%40email:pass@host.com",
			expected: "https://" + userInfoPlaceholder + "@host.com",
		},
		{
			name:     "percent-encoded password",
			input:    "https://user:pass%20word@host.com",
			expected: "https://" + userInfoPlaceholder + "@host.com",
		},
		{
			name:     "multiple percent-encoded chars",
			input:    "https://user%3Aname:pass%40word@host.com",
			expected: "https://" + userInfoPlaceholder + "@host.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeCredentialURLs(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
