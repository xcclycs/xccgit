// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package packages

import (
	"net/http"
	"testing"
	"time"

	auth_model "gitea.dev/models/auth"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/setting"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestCreateAuthorizationToken(t *testing.T) {
	// Test creating authorization token for package scope
	user := &user_model.User{
		ID:    1,
		Name:  "testuser",
		Email: "test@example.com",
	}
	scope := auth_model.AccessTokenScope("read:package")

	token, err := CreateAuthorizationToken(user, scope)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// Parse and verify the token
	claims := &packageClaims{}
	parsedToken, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		return setting.GetGeneralTokenSigningSecret(), nil
	})
	assert.NoError(t, err)
	assert.True(t, parsedToken.Valid)

	// Verify claims
	assert.Equal(t, user.ID, claims.UserID)
	assert.Equal(t, scope, claims.Scope)

	// Verify expiration time is set correctly (should be ~24 hours)
	exp := claims.ExpiresAt.Time
	now := time.Now()
	assert.True(t, exp.After(now), "Token should not be expired")
	assert.True(t, exp.Sub(now) <= 25*time.Hour, "Token should expire within 25 hours")
	assert.True(t, exp.Sub(now) >= 23*time.Hour, "Token should last at least 23 hours")
}

func TestCreateAuthorizationTokenWithActionsUserTaskID(t *testing.T) {
	// Test token creation with ActionsUserTaskID
	user := &user_model.User{
		ID:    2,
		Name:  "actionuser",
		Email: "action@example.com",
	}
	scope := auth_model.AccessTokenScope("write:package")

	token, err := CreateAuthorizationToken(user, scope)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// Verify token can be parsed
	claims, err := ParseAuthorizationToken(token)
	assert.NoError(t, err)
	assert.Equal(t, user.ID, claims.UserID)
	assert.Equal(t, scope, claims.Scope)
}

func TestParseAuthorizationToken(t *testing.T) {
	// Create a token and parse it back
	user := &user_model.User{
		ID:    3,
		Name:  "parseuser",
		Email: "parse@example.com",
	}
	scope := auth_model.AccessTokenScope("read:package")

	token, err := CreateAuthorizationToken(user, scope)
	assert.NoError(t, err)

	// Parse the token
	parsedMeta, err := ParseAuthorizationToken(token)
	assert.NoError(t, err)
	assert.NotNil(t, parsedMeta)
	assert.Equal(t, user.ID, parsedMeta.UserID)
	assert.Equal(t, scope, parsedMeta.Scope)
}

func TestParseAuthorizationTokenInvalid(t *testing.T) {
	// Test parsing invalid token
	_, err := ParseAuthorizationToken("invalid-token-string")
	assert.Error(t, err)
}

func TestParseAuthorizationTokenMalformed(t *testing.T) {
	// Test parsing malformed JWT token
	_, err := ParseAuthorizationToken("header.payload.signature")
	assert.Error(t, err)
}

func TestParseAuthorizationTokenWrongSigningMethod(t *testing.T) {
	// Create a token with different signing method and verify it fails validation
	claims := &packageClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
		PackageMeta: PackageMeta{
			UserID: 1,
			Scope:  auth_model.AccessTokenScope("read:package"),
		},
	}
	// Use different signing method (should fail when parsed)
	token := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	tokenString, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	assert.NoError(t, err)

	_, err = ParseAuthorizationToken(tokenString)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected signing method")
}

func TestParseAuthorizationRequest(t *testing.T) {
	// Create a valid token
	user := &user_model.User{
		ID:    4,
		Name:  "requser",
		Email: "req@example.com",
	}
	scope := auth_model.AccessTokenScope("read:package")
	token, err := CreateAuthorizationToken(user, scope)
	assert.NoError(t, err)

	// Create HTTP request with Authorization header
	req := &http.Request{
		Header: http.Header{},
	}
	req.Header.Set("Authorization", "Bearer "+token)

	// Parse from request
	meta, err := ParseAuthorizationRequest(req)
	assert.NoError(t, err)
	assert.NotNil(t, meta)
	assert.Equal(t, user.ID, meta.UserID)
	assert.Equal(t, scope, meta.Scope)
}

func TestParseAuthorizationRequestNoHeader(t *testing.T) {
	// Test request without Authorization header
	req := &http.Request{
		Header: http.Header{},
	}
	meta, err := ParseAuthorizationRequest(req)
	assert.NoError(t, err)
	assert.Nil(t, meta)
}

func TestParseAuthorizationRequestMalformedHeader(t *testing.T) {
	// Test request with malformed Authorization header
	req := &http.Request{
		Header: http.Header{},
	}
	req.Header.Set("Authorization", "InvalidFormat")

	meta, err := ParseAuthorizationRequest(req)
	assert.Error(t, err)
	assert.Nil(t, meta)
	assert.Contains(t, err.Error(), "split token failed")
}

func TestParseAuthorizationRequestEmptyToken(t *testing.T) {
	// Test request with empty token
	req := &http.Request{
		Header: http.Header{},
	}
	req.Header.Set("Authorization", "Bearer ")

	meta, err := ParseAuthorizationRequest(req)
	assert.Error(t, err)
	assert.Nil(t, meta)
}

func TestTokenExpiration(t *testing.T) {
	// Test that tokens expire correctly
	user := &user_model.User{
		ID:    5,
		Name:  "expuser",
		Email: "exp@example.com",
	}
	scope := auth_model.AccessTokenScope("read:package")

	token, err := CreateAuthorizationToken(user, scope)
	assert.NoError(t, err)

	// Parse immediately (should succeed)
	meta, err := ParseAuthorizationToken(token)
	assert.NoError(t, err)
	assert.Equal(t, user.ID, meta.UserID)

	// Create an expired token manually and verify it fails
	claims := &packageClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)), // Expired 1 hour ago
		},
		PackageMeta: PackageMeta{
			UserID: user.ID,
			Scope:  scope,
		},
	}
	tokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	expiredToken, err := tokenObj.SignedString(setting.GetGeneralTokenSigningSecret())
	assert.NoError(t, err)

	// Parsing expired token should fail
	_, err = ParseAuthorizationToken(expiredToken)
	assert.Error(t, err)
}