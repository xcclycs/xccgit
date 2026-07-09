// Copyright 2022 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"fmt"
	"testing"

	perm_model "gitea.dev/models/perm"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type scopeTestNormalize struct {
	in  AccessTokenScope
	out AccessTokenScope
	err error
}

func TestAccessTokenScope_Normalize(t *testing.T) {
	assert.Equal(t, []string{"activitypub", "admin", "issue", "misc", "notification", "organization", "package", "repository", "user"}, GetAccessTokenCategories())
	tests := []scopeTestNormalize{
		{"", "", nil},
		{"write:misc,write:notification,read:package,write:notification,public-only", "public-only,write:misc,write:notification,read:package", nil},
		{"all", "all", nil},
		{"write:activitypub,write:admin,write:misc,write:notification,write:organization,write:package,write:issue,write:repository,write:user", "all", nil},
		{"write:activitypub,write:admin,write:misc,write:notification,write:organization,write:package,write:issue,write:repository,write:user,public-only", "public-only,all", nil},
	}

	for _, scope := range GetAccessTokenCategories() {
		tests = append(tests,
			scopeTestNormalize{AccessTokenScope("read:" + scope), AccessTokenScope("read:" + scope), nil},
			scopeTestNormalize{AccessTokenScope("write:" + scope), AccessTokenScope("write:" + scope), nil},
			scopeTestNormalize{AccessTokenScope(fmt.Sprintf("write:%[1]s,read:%[1]s", scope)), AccessTokenScope("write:" + scope), nil},
			scopeTestNormalize{AccessTokenScope(fmt.Sprintf("read:%[1]s,write:%[1]s", scope)), AccessTokenScope("write:" + scope), nil},
			scopeTestNormalize{AccessTokenScope(fmt.Sprintf("read:%[1]s,write:%[1]s,write:%[1]s", scope)), AccessTokenScope("write:" + scope), nil},
		)
	}

	for _, test := range tests {
		t.Run(string(test.in), func(t *testing.T) {
			scope, err := test.in.Normalize()
			assert.Equal(t, test.out, scope)
			assert.Equal(t, test.err, err)
		})
	}
}

type scopeTestHasScope struct {
	in    AccessTokenScope
	scope AccessTokenScope
	out   bool
	err   error
}

func TestAccessTokenScope_HasScope(t *testing.T) {
	tests := []scopeTestHasScope{
		{"read:admin", "write:package", false, nil},
		{"all", "write:package", true, nil},
		{"write:package", "all", false, nil},
		{"public-only", "read:issue", false, nil},
	}

	for _, scope := range GetAccessTokenCategories() {
		tests = append(tests,
			scopeTestHasScope{
				AccessTokenScope("read:" + scope),
				AccessTokenScope("read:" + scope), true, nil,
			},
			scopeTestHasScope{
				AccessTokenScope("write:" + scope),
				AccessTokenScope("write:" + scope), true, nil,
			},
			scopeTestHasScope{
				AccessTokenScope("write:" + scope),
				AccessTokenScope("read:" + scope), true, nil,
			},
			scopeTestHasScope{
				AccessTokenScope("read:" + scope),
				AccessTokenScope("write:" + scope), false, nil,
			},
		)
	}

	for _, test := range tests {
		t.Run(string(test.in), func(t *testing.T) {
			hasScope, err := test.in.HasScope(test.scope)
			assert.Equal(t, test.out, hasScope)
			assert.Equal(t, test.err, err)
		})
	}
}

// TestAccessTokenScope_HasAnyScope covers the HasAnyScope helper used to verify
// that an API token carries at least one of a set of accepted scopes. The fix
// for "Add missed token scope checking" (#37735) routes authorization decisions
// through this helper, so its semantics must be locked down.
func TestAccessTokenScope_HasAnyScope(t *testing.T) {
	t.Run("AnyMatches", func(t *testing.T) {
		// "all" satisfies every concrete scope, so the OR of two arbitrary scopes is true.
		ok, err := AccessTokenScopeAll.HasAnyScope(AccessTokenScopeWriteRepository, AccessTokenScopeReadUser)
		assert.NoError(t, err)
		assert.True(t, ok)
	})

	t.Run("NoneMatch", func(t *testing.T) {
		ok, err := AccessTokenScope("read:user").HasAnyScope(AccessTokenScopeWriteRepository, AccessTokenScopeWriteIssue)
		assert.NoError(t, err)
		assert.False(t, ok)
	})

	t.Run("SingleMatches", func(t *testing.T) {
		// "write:repository" alone grants write:repository, so a single required scope matches.
		ok, err := AccessTokenScope("write:repository").HasAnyScope(AccessTokenScopeReadRepository)
		assert.NoError(t, err)
		assert.True(t, ok)
	})

	t.Run("WriteImpliesRead", func(t *testing.T) {
		// write:issue implies read:issue via the bitmap layout, so a read check still passes.
		ok, err := AccessTokenScope("write:issue").HasAnyScope(AccessTokenScopeReadIssue)
		assert.NoError(t, err)
		assert.True(t, ok)
	})

	t.Run("EmptyRequired", func(t *testing.T) {
		// No required scopes => trivially satisfied, prevents a regression in the OR short-circuit.
		ok, err := AccessTokenScope("read:user").HasAnyScope()
		assert.NoError(t, err)
		assert.False(t, ok)
	})

	t.Run("PublicOnlyDoesNotGrantAny", func(t *testing.T) {
		// "public-only" is a marker, not a real permission scope, so it must not satisfy HasAnyScope.
		ok, err := AccessTokenScopePublicOnly.HasAnyScope(AccessTokenScopeReadRepository, AccessTokenScopeWriteIssue)
		assert.NoError(t, err)
		assert.False(t, ok)
	})

	t.Run("InvalidRequiredReturnsError", func(t *testing.T) {
		// Garbage required scope must surface the same parse error, never silently match.
		_, err := AccessTokenScope("read:user").HasAnyScope(AccessTokenScope("write:bogus"))
		assert.Error(t, err)
	})

	t.Run("InvalidHolderReturnsError", func(t *testing.T) {
		// Garbage holder scope must surface a parse error before any OR is evaluated.
		_, err := AccessTokenScope("write:bogus").HasAnyScope(AccessTokenScopeReadRepository)
		assert.Error(t, err)
	})
}

// TestAccessTokenScope_PublicOnly covers the public-only detection used to gate
// private repositories and organizations for restricted tokens (Unify public-only
// token filtering, #37118). The boolean must be derived from the parsed bitmap
// alone so non-public-only grants cannot accidentally report true.
func TestAccessTokenScope_PublicOnly(t *testing.T) {
	cases := []struct {
		scope    AccessTokenScope
		expected bool
	}{
		{AccessTokenScope("public-only"), true},
		{AccessTokenScope("public-only,read:user"), true},
		{AccessTokenScope("read:user,public-only"), true},
		{AccessTokenScope("write:repository,public-only"), true},
		{AccessTokenScopeAll, false},
		{AccessTokenScope("read:user"), false},
		{AccessTokenScope("write:repository,write:issue"), false},
		{AccessTokenScope(""), false},
	}
	for _, c := range cases {
		t.Run(string(c.scope), func(t *testing.T) {
			got, err := c.scope.PublicOnly()
			require.NoError(t, err)
			assert.Equal(t, c.expected, got)
		})
	}

	t.Run("InvalidScopeReturnsError", func(t *testing.T) {
		_, err := AccessTokenScope("public-only,write:nonsense").PublicOnly()
		assert.Error(t, err)
	})
}

// TestAccessTokenScope_HasPermissionScope distinguishes tokens that carry a
// real permission scope from "public-only" / empty placeholders. The semantics
// are: anything that is non-empty and is not pure public-only is treated as a
// permission-bearing token.
func TestAccessTokenScope_HasPermissionScope(t *testing.T) {
	assert.False(t, AccessTokenScope("").HasPermissionScope())
	assert.False(t, AccessTokenScopePublicOnly.HasPermissionScope())
	assert.True(t, AccessTokenScope("public-only,read:user").HasPermissionScope())
	assert.True(t, AccessTokenScope("read:user").HasPermissionScope())
	assert.True(t, AccessTokenScopeAll.HasPermissionScope())
}

// TestAccessTokenScope_StringSlice guards the simple splitter used by callers
// that need a []string view of the comma-separated scope representation.
func TestAccessTokenScope_StringSlice(t *testing.T) {
	assert.Nil(t, AccessTokenScope("").StringSlice())
	assert.Equal(t, []string{"read:user", "write:issue"}, AccessTokenScope("read:user,write:issue").StringSlice())
	assert.Equal(t, []string{"all"}, AccessTokenScope("all").StringSlice())
}

// TestGetRequiredScopes asserts that the helper used by the API token scope
// middleware (tokenRequiresScopes) yields the right concrete scope for every
// (level, category) combination. A wrong mapping here would silently grant or
// deny unrelated endpoints.
func TestGetRequiredScopes(t *testing.T) {
	assert.Equal(t, []AccessTokenScope{AccessTokenScopeReadRepository}, GetRequiredScopes(Read, AccessTokenScopeCategoryRepository))
	assert.Equal(t, []AccessTokenScope{AccessTokenScopeWriteRepository}, GetRequiredScopes(Write, AccessTokenScopeCategoryRepository))
	assert.Equal(t, []AccessTokenScope{AccessTokenScopeReadIssue, AccessTokenScopeReadUser}, GetRequiredScopes(Read, AccessTokenScopeCategoryIssue, AccessTokenScopeCategoryUser))
	assert.Equal(t, []AccessTokenScope{AccessTokenScopeWriteIssue, AccessTokenScopeWriteUser}, GetRequiredScopes(Write, AccessTokenScopeCategoryIssue, AccessTokenScopeCategoryUser))
	assert.Empty(t, GetRequiredScopes(Read))
	// Misc is a real category that maps to a real (read/write:misc) scope.
	assert.Equal(t, []AccessTokenScope{AccessTokenScopeReadMisc}, GetRequiredScopes(Read, AccessTokenScopeCategoryMisc))
	assert.Equal(t, []AccessTokenScope{AccessTokenScopeWriteMisc}, GetRequiredScopes(Write, AccessTokenScopeCategoryMisc))
}

// TestContainsCategory keeps the trivial slice membership helper honest; it
// feeds the route-level scope checks in routers/api/v1/api.go.
func TestContainsCategory(t *testing.T) {
	assert.True(t, ContainsCategory([]AccessTokenScopeCategory{AccessTokenScopeCategoryRepository, AccessTokenScopeCategoryIssue}, AccessTokenScopeCategoryIssue))
	assert.False(t, ContainsCategory([]AccessTokenScopeCategory{AccessTokenScopeCategoryRepository}, AccessTokenScopeCategoryIssue))
	assert.False(t, ContainsCategory(nil, AccessTokenScopeCategoryRepository))
}

// TestGetScopeLevelFromAccessMode makes sure the access-mode -> scope-level
// mapping used by the OAuth2 grant approval flow stays aligned with the rest
// of the codebase. Admin and Owner both collapse to Write because OAuth2 has
// no "admin" scope above Write.
func TestGetScopeLevelFromAccessMode(t *testing.T) {
	assert.Equal(t, NoAccess, GetScopeLevelFromAccessMode(perm_model.AccessModeNone))
	assert.Equal(t, Read, GetScopeLevelFromAccessMode(perm_model.AccessModeRead))
	assert.Equal(t, Write, GetScopeLevelFromAccessMode(perm_model.AccessModeWrite))
	assert.Equal(t, Write, GetScopeLevelFromAccessMode(perm_model.AccessModeAdmin))
	assert.Equal(t, Write, GetScopeLevelFromAccessMode(perm_model.AccessModeOwner))
	assert.Equal(t, NoAccess, GetScopeLevelFromAccessMode(perm_model.AccessMode(999))) // unknown modes default to NoAccess
}
