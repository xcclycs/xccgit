// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package packages

import (
	"net/http"
	"testing"

	auth_model "gitea.dev/models/auth"
	user_model "gitea.dev/models/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAndParseAuthorizationToken(t *testing.T) {
	u := &user_model.User{ID: 1, Name: "user1"}
	scope := auth_model.AccessTokenScopeReadPackage

	token, err := CreateAuthorizationToken(u, scope)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	meta, err := ParseAuthorizationToken(token)
	require.NoError(t, err)
	require.NotNil(t, meta)
	assert.Equal(t, u.ID, meta.UserID)
	assert.Equal(t, scope, meta.Scope)
	assert.Zero(t, meta.ActionsUserTaskID)
}

func TestCreateAndParseAuthorizationTokenForActionsUser(t *testing.T) {
	u := &user_model.User{
		ID:        user_model.ActionsUserID,
		Name:      user_model.ActionsUserName,
		LoginName: "@" + user_model.ActionsUserName + "/42",
	}

	token, err := CreateAuthorizationToken(u, auth_model.AccessTokenScopeWritePackage)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	meta, err := ParseAuthorizationToken(token)
	require.NoError(t, err)
	require.NotNil(t, meta)
	assert.Equal(t, int64(42), meta.ActionsUserTaskID)
}

func TestParseAuthorizationRequest(t *testing.T) {
	u := &user_model.User{ID: 2, Name: "user2"}
	token, err := CreateAuthorizationToken(u, auth_model.AccessTokenScopeReadPackage)
	require.NoError(t, err)

	t.Run("NoHeader", func(t *testing.T) {
		req := &http.Request{Header: http.Header{}}
		meta, err := ParseAuthorizationRequest(req)
		require.NoError(t, err)
		assert.Nil(t, meta)
	})

	t.Run("ValidBearer", func(t *testing.T) {
		req := &http.Request{Header: http.Header{"Authorization": []string{"Bearer " + token}}}
		meta, err := ParseAuthorizationRequest(req)
		require.NoError(t, err)
		require.NotNil(t, meta)
		assert.Equal(t, u.ID, meta.UserID)
	})

	t.Run("MalformedHeader", func(t *testing.T) {
		req := &http.Request{Header: http.Header{"Authorization": []string{"Bearer"}}}
		meta, err := ParseAuthorizationRequest(req)
		require.Error(t, err)
		assert.Nil(t, meta)
	})
}

func TestParseAuthorizationTokenInvalid(t *testing.T) {
	tests := []string{
		"",
		"not-a-token",
		"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U",
	}
	for _, tc := range tests {
		meta, err := ParseAuthorizationToken(tc)
		require.Error(t, err, "token: %q", tc)
		assert.Nil(t, meta)
	}
}
