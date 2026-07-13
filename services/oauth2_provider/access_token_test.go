// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package oauth2_provider

import (
	"testing"
	"time"

	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestNewJwtRegisteredClaimsFromUser(t *testing.T) {
	exp := jwt.NewNumericDate(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))

	t.Run("ExplicitIssuer", func(t *testing.T) {
		defer test.MockVariableValue(&setting.OAuth2.JWTClaimIssuer, "https://auth.example.com")()
		defer test.MockVariableValue(&setting.AppURL, "https://gitea.example.com/")()

		claims := NewJwtRegisteredClaimsFromUser("my-client", 42, exp)
		assert.Equal(t, "https://auth.example.com", claims.Issuer)
		assert.Equal(t, jwt.ClaimStrings{"my-client"}, claims.Audience)
		assert.Equal(t, "42", claims.Subject)
		assert.Equal(t, exp, claims.ExpiresAt)
	})

	t.Run("FallbackToAppURL", func(t *testing.T) {
		defer test.MockVariableValue(&setting.OAuth2.JWTClaimIssuer, "")()
		defer test.MockVariableValue(&setting.AppURL, "https://gitea.example.com/sub/")()

		claims := NewJwtRegisteredClaimsFromUser("other-client", 7, exp)
		assert.Equal(t, "https://gitea.example.com/sub", claims.Issuer)
		assert.Equal(t, jwt.ClaimStrings{"other-client"}, claims.Audience)
		assert.Equal(t, "7", claims.Subject)
	})
}
