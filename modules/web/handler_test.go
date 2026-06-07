// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gitea.dev/modules/web/types"

	"github.com/stretchr/testify/assert"
)

func TestResponseWriter_Write(t *testing.T) {
	// Test that Write sets default status to 200 if not set
	w := httptest.NewRecorder()
	rw := &responseWriter{respWriter: w}

	data := []byte("test content")
	n, err := rw.Write(data)

	assert.NoError(t, err)
	assert.Equal(t, len(data), n)
	assert.Equal(t, http.StatusOK, rw.status)
	assert.Equal(t, "test content", w.Body.String())
}

func TestResponseWriter_WriteHeader(t *testing.T) {
	// Test that WriteHeader sets the status code
	w := httptest.NewRecorder()
	rw := &responseWriter{respWriter: w}

	rw.WriteHeader(http.StatusNotFound)
	assert.Equal(t, http.StatusNotFound, rw.status)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestResponseWriter_Header(t *testing.T) {
	// Test that Header returns the underlying response writer's header
	w := httptest.NewRecorder()
	rw := &responseWriter{respWriter: w}

	rw.Header().Set("Content-Type", "application/json")
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
}

func TestResponseWriter_WrittenStatus(t *testing.T) {
	// Test WrittenStatus method
	w := httptest.NewRecorder()
	rw := &responseWriter{respWriter: w}

	// Initially 0
	assert.Equal(t, 0, rw.WrittenStatus())

	// After WriteHeader
	rw.WriteHeader(http.StatusCreated)
	assert.Equal(t, http.StatusCreated, rw.WrittenStatus())
}

func TestResponseWriter_Hijack(t *testing.T) {
	t.Run("hijackable", func(t *testing.T) {
		// Test with a hijackable response writer
		w := httptest.NewRecorder()
		rw := &responseWriter{respWriter: w}

		// httptest.ResponseRecorder doesn't support hijack
		conn, buf, err := rw.Hijack()
		assert.Nil(t, conn)
		assert.Nil(t, buf)
		assert.Equal(t, http.ErrNotSupported, err)
	})
}

func TestHasResponseBeenWritten(t *testing.T) {
	t.Run("no response written", func(t *testing.T) {
		rw := &responseWriter{status: 0}
		argsIn := []any{rw}
		assert.False(t, hasResponseBeenWritten(argsIn))
	})

	t.Run("response written", func(t *testing.T) {
		rw := &responseWriter{status: http.StatusOK}
		argsIn := []any{rw}
		assert.True(t, hasResponseBeenWritten(argsIn))
	})

	t.Run("no status provider", func(t *testing.T) {
		argsIn := []any{"not a status provider"}
		assert.False(t, hasResponseBeenWritten(argsIn))
	})
}

func TestExecuteMiddlewaresHandler(t *testing.T) {
	t.Run("no middlewares", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/test", nil)

		called := false
		endpoint := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			w.WriteHeader(http.StatusOK)
		})

		executeMiddlewaresHandler(w, req, nil, endpoint)
		assert.True(t, called)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("with middlewares", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/test", nil)

		middlewareCalled := false
		handlerCalled := false

		middleware := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				middlewareCalled = true
				next.ServeHTTP(w, r)
			})
		}

		endpoint := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handlerCalled = true
			w.WriteHeader(http.StatusAccepted)
		})

		executeMiddlewaresHandler(w, req, []middlewareProvider{middleware}, endpoint)
		assert.True(t, middlewareCalled)
		assert.True(t, handlerCalled)
		assert.Equal(t, http.StatusAccepted, w.Code)
	})

	t.Run("multiple middlewares", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/test", nil)

		order := []int{}

		mw1 := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, 1)
				next.ServeHTTP(w, r)
			})
		}

		mw2 := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, 2)
				next.ServeHTTP(w, r)
			})
		}

		endpoint := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			order = append(order, 3)
			w.WriteHeader(http.StatusOK)
		})

		executeMiddlewaresHandler(w, req, []middlewareProvider{mw1, mw2}, endpoint)
		// Middlewares should be executed in reverse order when wrapping
		assert.Equal(t, []int{1, 2, 3}, order)
	})
}

// mockResponseStatusProvider for testing
type mockStatusProvider struct {
	status int
}

func (m *mockStatusProvider) WrittenStatus() int {
	return m.status
}

var _ types.ResponseStatusProvider = &mockStatusProvider{}
