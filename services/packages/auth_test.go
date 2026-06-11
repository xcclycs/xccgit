// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package packages

import (
	"net/http"
	"testing"

	auth_model "gitea.dev/models/auth"
	user_model "gitea.dev/models/user"
	"gitea.dev/models/unittest"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAuthorizationToken(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	t.Run("creates valid JWT token", func(t *testing.T) {
		user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})

		token, err := CreateAuthorizationToken(user, auth_model.AccessTokenScope("packages:read"))
		require.NoError(t, err)
		require.NotEmpty(t, token)

		claims := jwt.MapClaims{}
		_, err = jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
			return []byte("test-secret"), nil
		})
		assert.NoError(t, err)

		assert.Equal(t, float64(user.ID), claims["UserID"])
		assert.Equal(t, "packages:read", claims["Scope"])
	})

	t.Run("includes actions user task ID", func(t *testing.T) {
		user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})

		token, err := CreateAuthorizationToken(user, auth_model.AccessTokenScope("packages:write"))
		require.NoError(t, err)

		claims := jwt.MapClaims{}
		_, err = jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
			return []byte("test-secret"), nil
		})
		assert.NoError(t, err)

		assert.Contains(t, claims, "ActionsUserTaskID")
	})
}

func TestParseAuthorizationRequest(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	t.Run("missing authorization header", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/packages", nil)
		meta, err := ParseAuthorizationRequest(req)

		assert.NoError(t, err)
		assert.Nil(t, meta)
	})

	t.Run("invalid authorization format", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/packages", nil)
		req.Header.Set("Authorization", "Invalid")

		meta, err := ParseAuthorizationRequest(req)

		assert.Error(t, err)
		assert.Nil(t, meta)
	})

	t.Run("valid token", func(t *testing.T) {
		user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})

		token, err := CreateAuthorizationToken(user, auth_model.AccessTokenScope("packages:read"))
		require.NoError(t, err)

		req, _ := http.NewRequest("GET", "/packages", nil)
		req.Header.Set("Authorization", "Bearer "+token)

		meta, err := ParseAuthorizationRequest(req)

		assert.NoError(t, err)
		assert.NotNil(t, meta)
		assert.Equal(t, user.ID, meta.UserID)
	})
}

func TestParseAuthorizationToken(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())

	t.Run("invalid token", func(t *testing.T) {
		_, err := ParseAuthorizationToken("invalid-token")
		assert.Error(t, err)
	})

	t.Run("valid token", func(t *testing.T) {
		user := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: 1})

		token, err := CreateAuthorizationToken(user, auth_model.AccessTokenScope("packages:write"))
		require.NoError(t, err)

		meta, err := ParseAuthorizationToken(token)

		assert.NoError(t, err)
		assert.Equal(t, user.ID, meta.UserID)
		assert.Equal(t, auth_model.AccessTokenScope("packages:write"), meta.Scope)
	})
}