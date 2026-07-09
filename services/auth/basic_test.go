// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"encoding/base64"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestParseAuthBasic covers the basic-auth header parser used by the Basic
// authentication method. The function decides which part of the
// "Authorization" header is the access token versus a real username/password,
// so a regression could let attackers use either field as a credential. The
// test exercises every documented shape (token-as-username, token-as-password,
// "x-oauth-basic" sentinel, missing header) and a few non-token edge cases.
func TestParseAuthBasic(t *testing.T) {
	cases := []struct {
		name           string
		headerValue    string
		setHeader      bool
		wantAuthToken  string
		wantUname      string
		wantPasswd     string
		wantEmptyToken bool
	}{
		{
			name:           "no-header",
			setHeader:      false,
			wantEmptyToken: true,
		},
		{
			name:          "token-as-username",
			setHeader:     true,
			headerValue:   "Basic " + basicAuth("deadbeef", ""),
			wantAuthToken: "deadbeef",
			wantUname:     "deadbeef",
			wantPasswd:    "",
		},
		{
			name:          "token-as-password",
			setHeader:     true,
			headerValue:   "Basic " + basicAuth("alice", "s3cr3t"),
			wantAuthToken: "s3cr3t",
			wantUname:     "alice",
			wantPasswd:    "s3cr3t",
		},
		{
			name:          "x-oauth-basic-sentinel-makes-password-a-noop",
			setHeader:     true,
			headerValue:   "Basic " + basicAuth("deadbeef", "x-oauth-basic"),
			wantAuthToken: "deadbeef",
			wantUname:     "deadbeef",
			wantPasswd:    "x-oauth-basic",
		},
		{
			name:           "bearer-is-not-basic",
			setHeader:      true,
			headerValue:    "Bearer abc",
			wantEmptyToken: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, "http://example/", nil)
			if c.setHeader {
				req.Header.Set("Authorization", c.headerValue)
			}
			got := (&Basic{}).parseAuthBasic(req)
			if c.wantEmptyToken {
				assert.Empty(t, got.authToken, "must not derive a token")
				assert.Empty(t, got.uname)
				assert.Empty(t, got.passwd)
				return
			}
			assert.Equal(t, c.wantAuthToken, got.authToken)
			assert.Equal(t, c.wantUname, got.uname)
			assert.Equal(t, c.wantPasswd, got.passwd)
		})
	}
}

// basicAuth returns the base64-encoded "user:password" pair as used by HTTP
// Basic auth. Centralizing it keeps the test table readable.
func basicAuth(user, password string) string {
	return base64.StdEncoding.EncodeToString([]byte(user + ":" + password))
}
