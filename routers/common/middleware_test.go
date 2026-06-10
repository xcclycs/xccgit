// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package common

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"

	"github.com/stretchr/testify/assert"
)

// TestSecurityHeadersHandler_SetsHeaders tests that security headers are set correctly
func TestSecurityHeadersHandler_SetsHeaders(t *testing.T) {
	defer test.MockVariableValue(&setting.Security.XContentTypeOptions, "nosniff")()
	defer test.MockVariableValue(&setting.Security.XFrameOptions, "DENY")()

	handler := SecurityHeadersHandler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp := httptest.NewRecorder()

	// Create a next handler that we can verify was called
	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler(next).ServeHTTP(resp, req)

	assert.True(t, nextCalled, "next handler should be called")
	assert.Equal(t, "nosniff", resp.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", resp.Header().Get("X-Frame-Options"))
}

// TestSecurityHeadersHandler_UnsetHeaders tests that headers are not set when configured as "unset"
func TestSecurityHeadersHandler_UnsetHeaders(t *testing.T) {
	defer test.MockVariableValue(&setting.Security.XContentTypeOptions, "unset")()
	defer test.MockVariableValue(&setting.Security.XFrameOptions, "unset")()

	handler := SecurityHeadersHandler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp := httptest.NewRecorder()

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler(next).ServeHTTP(resp, req)

	// Headers should not be set when configured as "unset"
	assert.Empty(t, resp.Header().Get("X-Content-Type-Options"))
	assert.Empty(t, resp.Header().Get("X-Frame-Options"))
}

// TestSecurityHeadersHandler_DifferentValues tests different security header values
func TestSecurityHeadersHandler_DifferentValues(t *testing.T) {
	testCases := []struct {
		name              string
		contentType       string
		frameOptions      string
		expectContentType bool
		expectFrame       bool
	}{
		{"both set", "nosniff", "SAMEORIGIN", true, true},
		{"content type only", "nosniff", "unset", true, false},
		{"frame options only", "unset", "DENY", false, true},
		{"both unset", "unset", "unset", false, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			defer test.MockVariableValue(&setting.Security.XContentTypeOptions, tc.contentType)()
			defer test.MockVariableValue(&setting.Security.XFrameOptions, tc.frameOptions)()

			handler := SecurityHeadersHandler()

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			resp := httptest.NewRecorder()

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			handler(next).ServeHTTP(resp, req)

			if tc.expectContentType {
				assert.NotEmpty(t, resp.Header().Get("X-Content-Type-Options"))
			} else {
				assert.Empty(t, resp.Header().Get("X-Content-Type-Options"))
			}

			if tc.expectFrame {
				assert.NotEmpty(t, resp.Header().Get("X-Frame-Options"))
			} else {
				assert.Empty(t, resp.Header().Get("X-Frame-Options"))
			}
		})
	}
}

// TestSecurityHeadersHandler_Chaining tests that headers are set before next handler
func TestSecurityHeadersHandler_Chaining(t *testing.T) {
	defer test.MockVariableValue(&setting.Security.XContentTypeOptions, "nosniff")()
	defer test.MockVariableValue(&setting.Security.XFrameOptions, "DENY")()

	handler := SecurityHeadersHandler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp := httptest.NewRecorder()

	var headerCheckResult bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check that headers are already set when next handler is called
		headerCheckResult = w.Header().Get("X-Content-Type-Options") == "nosniff" &&
			w.Header().Get("X-Frame-Options") == "DENY"
		w.WriteHeader(http.StatusOK)
	})

	handler(next).ServeHTTP(resp, req)

	assert.True(t, headerCheckResult, "headers should be set before next handler runs")
}

// TestProtocolMiddlewares_ReturnsHandlers tests that ProtocolMiddlewares returns handlers
func TestProtocolMiddlewares_ReturnsHandlers(t *testing.T) {
	handlers := ProtocolMiddlewares()
	assert.NotNil(t, handlers)
	assert.NotEmpty(t, handlers)
}

// TestProtocolMiddlewares_IncludesRequiredHandlers tests that required middlewares are included
func TestProtocolMiddlewares_IncludesRequiredHandlers(t *testing.T) {
	// ProtocolMiddlewares should always include:
	// - ChiRoutePathHandler
	// - RequestContextHandler
	// - SecurityHeadersHandler

	handlers := ProtocolMiddlewares()
	assert.GreaterOrEqual(t, len(handlers), 3, "should have at least 3 required handlers")
}

// TestSecurityHeadersHandler_DifferentMethods tests handler with different HTTP methods
func TestSecurityHeadersHandler_DifferentMethods(t *testing.T) {
	defer test.MockVariableValue(&setting.Security.XContentTypeOptions, "nosniff")()
	defer test.MockVariableValue(&setting.Security.XFrameOptions, "DENY")()

	methods := []string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
		http.MethodPatch,
		http.MethodHead,
		http.MethodOptions,
	}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			handler := SecurityHeadersHandler()

			req := httptest.NewRequest(method, "/", nil)
			resp := httptest.NewRecorder()

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			handler(next).ServeHTTP(resp, req)

			assert.Equal(t, "nosniff", resp.Header().Get("X-Content-Type-Options"))
			assert.Equal(t, "DENY", resp.Header().Get("X-Frame-Options"))
		})
	}
}

// TestSecurityHeadersHandler_PanicRecovery tests that panic is handled by outer middleware
func TestSecurityHeadersHandler_PanicRecovery(t *testing.T) {
	defer test.MockVariableValue(&setting.Security.XContentTypeOptions, "nosniff")()
	defer test.MockVariableValue(&setting.Security.XFrameOptions, "DENY")()

	handler := SecurityHeadersHandler()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp := httptest.NewRecorder()

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	// SecurityHeadersHandler itself doesn't recover from panic
	// That's handled by RequestContextHandler in the middleware chain
	assert.Panics(t, func() {
		handler(next).ServeHTTP(resp, req)
	})
}

// TestSecurityHeadersHandler_MultipleRequests tests handler with multiple requests
func TestSecurityHeadersHandler_MultipleRequests(t *testing.T) {
	defer test.MockVariableValue(&setting.Security.XContentTypeOptions, "nosniff")()
	defer test.MockVariableValue(&setting.Security.XFrameOptions, "SAMEORIGIN")()

	handler := SecurityHeadersHandler()

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		resp := httptest.NewRecorder()

		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

		handler(next).ServeHTTP(resp, req)

		assert.Equal(t, "nosniff", resp.Header().Get("X-Content-Type-Options"))
		assert.Equal(t, "SAMEORIGIN", resp.Header().Get("X-Frame-Options"))
	}
}
