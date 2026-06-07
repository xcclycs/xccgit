// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

func TestIsValidMethod(t *testing.T) {
	// Test valid HTTP methods
	validMethods := []string{
		http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodHead, http.MethodOptions,
		http.MethodConnect, http.MethodTrace,
	}

	for _, method := range validMethods {
		t.Run("valid: "+method, func(t *testing.T) {
			assert.True(t, isValidMethod(method))
		})
	}

	// Test invalid methods
	invalidMethods := []string{
		"INVALID", "GETT", "POSTT", "", "get", "post",
	}

	for _, method := range invalidMethods {
		t.Run("invalid: "+method, func(t *testing.T) {
			assert.False(t, isValidMethod(method))
		})
	}
}

func TestRouterPathMatcher_MatchPath(t *testing.T) {
	t.Run("method mismatch", func(t *testing.T) {
		pattern := patternRegexp("/test")
		matcher := newRouterPathMatcher("GET", pattern, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		// Create a chi context with POST method
		rctx := chi.NewRouteContext()
		rctx.RouteMethod = "POST"

		matched := matcher.matchPath(rctx, "/test")
		assert.False(t, matched)
	})

	t.Run("method match", func(t *testing.T) {
		pattern := patternRegexp("/test")
		matcher := newRouterPathMatcher("GET", pattern, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		rctx := chi.NewRouteContext()
		rctx.RouteMethod = "GET"

		matched := matcher.matchPath(rctx, "/test")
		assert.True(t, matched)
	})

	t.Run("path mismatch", func(t *testing.T) {
		pattern := patternRegexp("/test")
		matcher := newRouterPathMatcher("GET", pattern, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		rctx := chi.NewRouteContext()
		rctx.RouteMethod = "GET"

		matched := matcher.matchPath(rctx, "/other")
		assert.False(t, matched)
	})
}

func TestRouterPathGroupPattern(t *testing.T) {
	t.Run("simple pattern", func(t *testing.T) {
		p := patternRegexp("/users/<id>")
		assert.NotNil(t, p.re)
		assert.Equal(t, "/users/<id>", p.pattern)
		assert.Len(t, p.params, 1)
		assert.Equal(t, "id", p.params[0].name)
	})

	t.Run("pattern with custom regexp", func(t *testing.T) {
		p := patternRegexp("/users/<id:\\d+>")
		assert.NotNil(t, p.re)
		assert.Len(t, p.params, 1)
		assert.Equal(t, "id", p.params[0].name)

		// Should match digits
		assert.True(t, p.re.MatchString("/users/123"))
		// Should not match non-digits
		assert.False(t, p.re.MatchString("/users/abc"))
	})

	t.Run("pattern with wildcard", func(t *testing.T) {
		p := patternRegexp("/files/<path:*>")
		assert.NotNil(t, p.re)
		assert.Len(t, p.params, 1)
		assert.Equal(t, "path", p.params[0].name)
		assert.True(t, p.params[0].pathSepEnd)
	})

	t.Run("multiple parameters", func(t *testing.T) {
		p := patternRegexp("/users/<user>/repos/<repo>")
		assert.NotNil(t, p.re)
		assert.Len(t, p.params, 2)
		assert.Equal(t, "user", p.params[0].name)
		assert.Equal(t, "repo", p.params[1].name)
	})
}

func TestRouterPathGroup_ServeHTTP(t *testing.T) {
	t.Run("no matchers", func(t *testing.T) {
		r := NewRouter()
		group := &RouterPathGroup{r: r, pathParam: "path"}

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/test", nil)

		// Should call not found handler
		group.ServeHTTP(w, req)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestNewRouterPathMatcher(t *testing.T) {
	t.Run("single method", func(t *testing.T) {
		pattern := patternRegexp("/test")
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		matcher := newRouterPathMatcher("GET", pattern, handler)
		assert.NotNil(t, matcher)
		assert.True(t, matcher.methods.Contains("GET"))
		assert.False(t, matcher.methods.Contains("POST"))
	})

	t.Run("multiple methods", func(t *testing.T) {
		pattern := patternRegexp("/test")
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		matcher := newRouterPathMatcher("GET,POST,PUT", pattern, handler)
		assert.NotNil(t, matcher)
		assert.True(t, matcher.methods.Contains("GET"))
		assert.True(t, matcher.methods.Contains("POST"))
		assert.True(t, matcher.methods.Contains("PUT"))
		assert.False(t, matcher.methods.Contains("DELETE"))
	})

	t.Run("invalid method panics", func(t *testing.T) {
		pattern := patternRegexp("/test")
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		assert.Panics(t, func() {
			newRouterPathMatcher("INVALID", pattern, handler)
		})
	})
}

func TestPatternRegexp_InvalidPattern(t *testing.T) {
	t.Run("unclosed parameter", func(t *testing.T) {
		assert.Panics(t, func() {
			patternRegexp("/users/<id")
		})
	})
}
