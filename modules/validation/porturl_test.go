// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package validation

import (
	"testing"

	"gitea.dev/modules/setting"

	"github.com/stretchr/testify/assert"
)

func TestPortOnly(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		// Standard host:port
		{"example.com:8080", "8080"},
		{"127.0.0.1:443", "443"},
		// IPv6 host:port (must use the bracketed form for the cut to work)
		{"[::1]:8080", "8080"},
		{"[2001:db8::1]:443", "443"},
		// No port at all
		{"example.com", ""},
		{"127.0.0.1", ""},
		// Bare IPv6 (no port, no brackets). The function is not designed to
		// parse this; it falls through the bracket checks and returns the
		// substring after the first ":" — documenting that quirk here so a
		// future refactor does not silently change behavior. Callers should
		// always pass bracketed IPv6 literals.
		{"::1", ":1"},
		// Bracketed IPv6 without port (rare, but valid syntax) -- "]" present,
		// no colon after "]": should return "".
		{"[::1]", ""},
		// Empty input
		{"", ""},
		// Empty port
		{"example.com:", ""},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			assert.Equal(t, c.want, portOnly(c.in))
		})
	}
}

func TestValidPort(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"", true}, // empty is the "no port specified" case
		{"80", true},
		{"8080", true},
		{"65535", true},
		{"0", true},
		// Non-digit characters must be rejected.
		{"3x4", false},
		{"80a", false},
		{"a", false},
		// Even a single dot trips it.
		{"80.0", false},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			assert.Equal(t, c.want, validPort(c.in))
		})
	}
}

func TestIsValidSiteURL_SchemeAllowedList(t *testing.T) {
	// IsValidSiteURL enforces the configured scheme allow-list. We pin the
	// global for the duration of this test, restoring the previous value
	// afterwards so we don't pollute other tests.
	prev := setting.Service.ValidSiteURLSchemes
	t.Cleanup(func() { setting.Service.ValidSiteURLSchemes = prev })

	setting.Service.ValidSiteURLSchemes = []string{"http", "https"}

	cases := []struct {
		url   string
		valid bool
		desc  string
	}{
		{"http://example.com/", true, "http with default port allowed"},
		{"https://example.com/", true, "https with default port allowed"},
		{"http://example.com:8080/path", true, "http with explicit port allowed"},
		{"ftp://example.com/", false, "ftp scheme must be rejected"},
		{"javascript://example.com/", false, "javascript scheme must be rejected"},
		{"file:///etc/passwd", false, "file scheme must be rejected"},
		{"", false, "empty input must be rejected"},
		{"not a url", false, "non-URL input must be rejected"},
		{"http://example.com:3x4/", false, "invalid port must be rejected"},
		{"http://[::1]/", true, "loopback IPv6 with default port allowed"},
		{"http://[::1]:8080/", true, "loopback IPv6 with explicit port allowed"},
	}
	for _, c := range cases {
		t.Run(c.desc, func(t *testing.T) {
			assert.Equal(t, c.valid, IsValidSiteURL(c.url))
		})
	}
}

func TestIsValidSiteURL_EmptySchemeListRejectsAll(t *testing.T) {
	// An empty allow-list is the most restrictive configuration. Every URL
	// must be rejected, regardless of scheme.
	prev := setting.Service.ValidSiteURLSchemes
	t.Cleanup(func() { setting.Service.ValidSiteURLSchemes = prev })
	setting.Service.ValidSiteURLSchemes = nil

	assert.False(t, IsValidSiteURL("http://example.com/"))
	assert.False(t, IsValidSiteURL("https://example.com/"))
	assert.False(t, IsValidSiteURL("ftp://example.com/"))
}
