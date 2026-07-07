// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBasic_parseAuthBasic(t *testing.T) {
	b := &Basic{}

	tests := []struct {
		name           string
		authHeader     string
		expectAuthToken string
		expectUname    string
		expectPasswd   string
	}{
		{
			name:           "no auth header",
			authHeader:     "",
			expectAuthToken: "",
			expectUname:    "",
			expectPasswd:   "",
		},
		{
			name:           "basic auth with username as token",
			authHeader:     "Basic dGVzdHVzZXI6eC1vYXV0aC1iYXNpYw==", // testuser:x-oauth-basic
			expectAuthToken: "testuser",
			expectUname:    "testuser",
			expectPasswd:   "x-oauth-basic",
		},
		{
			name:           "basic auth with password as token",
			authHeader:     "Basic dGVzdHVzZXI6cGFzc3dvcmQ=", // testuser:password
			expectAuthToken: "password",
			expectUname:    "testuser",
			expectPasswd:   "password",
		},
		{
			name:           "basic auth with empty password",
			authHeader:     "Basic dGVzdHVzZXI6", // testuser:
			expectAuthToken: "testuser",
			expectUname:    "testuser",
			expectPasswd:   "",
		},
		{
			name:           "bearer token not basic auth",
			authHeader:     "Bearer sometoken",
			expectAuthToken: "",
			expectUname:    "",
			expectPasswd:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &http.Request{
				Header: http.Header{},
			}
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			result := b.parseAuthBasic(req)
			assert.Equal(t, tt.expectAuthToken, result.authToken, "authToken mismatch")
			assert.Equal(t, tt.expectUname, result.uname, "uname mismatch")
			assert.Equal(t, tt.expectPasswd, result.passwd, "passwd mismatch")
		})
	}
}

func TestBasic_Name(t *testing.T) {
	b := &Basic{}
	assert.Equal(t, BasicMethodName, b.Name())
}

func TestGroup_Name(t *testing.T) {
	// Test group with single method
	g := NewGroup(&Basic{})
	assert.Equal(t, BasicMethodName, g.Name())

	// Test group with multiple methods
	g2 := NewGroup(&Basic{}, &Basic{})
	assert.Equal(t, BasicMethodName+","+BasicMethodName, g2.Name())
}

func TestGroup_Add(t *testing.T) {
	g := NewGroup()
	assert.Equal(t, "", g.Name())

	g.Add(&Basic{})
	assert.Equal(t, BasicMethodName, g.Name())

	g.Add(&Basic{})
	assert.Equal(t, BasicMethodName+","+BasicMethodName, g.Name())
}

func TestGetAccessScope(t *testing.T) {
	// Test getting access scope from different login methods
	store := &mockDataStore{data: make(map[string]any)}

	// Test with ApiTokenScope set directly
	store.data["ApiTokenScope"] = AccessTokenScopeAll
	scope := GetAccessScope(store)
	assert.Equal(t, AccessTokenScopeAll, scope)

	// Test with OAuth2TokenMethodName
	store.data = map[string]any{"LoginMethod": OAuth2TokenMethodName}
	scope = GetAccessScope(store)
	assert.Equal(t, AccessTokenScopeAll, scope)

	// Test with BasicMethodName
	store.data = map[string]any{"LoginMethod": BasicMethodName}
	scope = GetAccessScope(store)
	assert.Equal(t, AccessTokenScopeAll, scope)

	// Test with AccessTokenMethodName
	store.data = map[string]any{"LoginMethod": AccessTokenMethodName}
	scope = GetAccessScope(store)
	assert.Equal(t, AccessTokenScopeAll, scope)

	// Test with ActionTokenMethodName (should return empty scope)
	store.data = map[string]any{"LoginMethod": ActionTokenMethodName}
	scope = GetAccessScope(store)
	assert.Equal(t, "", scope)

	// Test with unknown login method
	store.data = map[string]any{"LoginMethod": "unknown"}
	scope = GetAccessScope(store)
	assert.Equal(t, "", scope)
}

// mockDataStore implements DataStore for testing
type mockDataStore struct {
	data map[string]any
}

func (m *mockDataStore) GetData() map[string]any {
	return m.data
}