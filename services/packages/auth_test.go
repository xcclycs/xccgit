// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package packages

import (
	"net/http"
	"testing"

	auth_model "gitea.dev/models/auth"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/setting"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAndParseAuthorizationToken(t *testing.T) {
	user := &user_model.User{
		ID:    123,
		Name:  "testuser",
		Email: "test@example.com",
	}

	tests := []struct {
		name  string
		scope auth_model.AccessTokenScope
	}{
		{
			name:  "read scope",
			scope: auth_model.AccessTokenScopeRead,
		},
		{
			name:  "write scope",
			scope: auth_model.AccessTokenScopeWrite,
		},
		{
			name:  "all scope",
			scope: auth_model.AccessTokenScopeAll,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := CreateAuthorizationToken(user, tt.scope)
			require.NoError(t, err)
			assert.NotEmpty(t, token)

			// Verify the token can be parsed
			meta, err := ParseAuthorizationToken(token)
			require.NoError(t, err)
			assert.NotNil(t, meta)
			assert.Equal(t, user.ID, meta.UserID)
			assert.Equal(t, tt.scope, meta.Scope)
		})
	}
}

func TestParseAuthorizationTokenInvalid(t *testing.T) {
	tests := []struct {
		name      string
		token     string
		expectErr bool
	}{
		{
			name:      "empty token",
			token:     "",
			expectErr: true,
		},
		{
			name:      "invalid token format",
			token:     "invalid-token",
			expectErr: true,
		},
		{
			name:      "token signed with wrong secret",
			token:     "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySUQiOjEyM30.wrongsignature",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseAuthorizationToken(tt.token)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestParseAuthorizationRequest(t *testing.T) {
	user := &user_model.User{
		ID:    123,
		Name:  "testuser",
		Email: "test@example.com",
	}

	t.Run("valid authorization header", func(t *testing.T) {
		token, err := CreateAuthorizationToken(user, auth_model.AccessTokenScopeRead)
		require.NoError(t, err)

		req := &http.Request{
			Header: http.Header{},
		}
		req.Header.Set("Authorization", "Bearer "+token)

		meta, err := ParseAuthorizationRequest(req)
		require.NoError(t, err)
		assert.NotNil(t, meta)
		assert.Equal(t, user.ID, meta.UserID)
	})

	t.Run("empty authorization header", func(t *testing.T) {
		req := &http.Request{
			Header: http.Header{},
		}

		meta, err := ParseAuthorizationRequest(req)
		// nil nil is returned when auth method is not applicable
		assert.Nil(t, meta)
		assert.NoError(t, err)
	})

	t.Run("malformed authorization header - missing space", func(t *testing.T) {
		req := &http.Request{
			Header: http.Header{},
		}
		req.Header.Set("Authorization", "BearerTokenNoSpace")

		meta, err := ParseAuthorizationRequest(req)
		assert.Nil(t, meta)
		assert.Error(t, err)
	})

	t.Run("invalid token in authorization header", func(t *testing.T) {
		req := &http.Request{
			Header: http.Header{},
		}
		req.Header.Set("Authorization", "Bearer invalid-token")

		meta, err := ParseAuthorizationRequest(req)
		assert.Nil(t, meta)
		assert.Error(t, err)
	})
}

func TestPackageMetaFields(t *testing.T) {
	// Create a user that is an ActionsUser with a task ID
	user := &user_model.User{
		ID:    999,
		Name:  user_model.ActionsUserName,
		Email: "actions@example.com",
	}
	// Set ActionsUserTaskID via the internal mechanism
	// In practice, this would be set when the user is created as an actions user

	token, err := CreateAuthorizationToken(user, auth_model.AccessTokenScopeRead)
	require.NoError(t, err)

	meta, err := ParseAuthorizationToken(token)
	require.NoError(t, err)
	assert.Equal(t, user.ID, meta.UserID)
	assert.Equal(t, auth_model.AccessTokenScopeRead, meta.Scope)
}