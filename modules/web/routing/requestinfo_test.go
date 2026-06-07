// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package routing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gitea.dev/modules/graceful"
	"gitea.dev/modules/log"
	"gitea.dev/modules/process"
	"gitea.dev/modules/setting"

	"github.com/stretchr/testify/assert"
)

func TestNewRequestInfoHandler_NoRouteLog(t *testing.T) {
	// Test when route log is disabled
	originalEnabled := setting.IsRouteLogEnabled
	setting.IsRouteLogEnabled = func() bool { return false }
	defer func() { setting.IsRouteLogEnabled = originalEnabled }()

	handler := NewRequestInfoHandler()
	assert.NotNil(t, handler)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		// Check that request record exists in context
		record := getRequestRecord(r.Context())
		assert.NotNil(t, record)
		w.WriteHeader(http.StatusOK)
	})

	middleware := handler(next)
	middleware.ServeHTTP(w, req)

	assert.True(t, called)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestNewRequestInfoHandler_WithRouteLog(t *testing.T) {
	// Test when route log is enabled
	originalEnabled := setting.IsRouteLogEnabled
	setting.IsRouteLogEnabled = func() bool { return true }
	defer func() { setting.IsRouteLogEnabled = originalEnabled }()

	// Initialize graceful manager for test
	graceful.InitManager(context.Background())

	handler := NewRequestInfoHandler()
	assert.NotNil(t, handler)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/test", nil)

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		// Check that request record exists in context
		record := getRequestRecord(r.Context())
		assert.NotNil(t, record)
		assert.NotNil(t, record.request)
		assert.False(t, record.startTime.IsZero())
		w.WriteHeader(http.StatusCreated)
	})

	middleware := handler(next)
	middleware.ServeHTTP(w, req)

	assert.True(t, called)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestNewRequestInfoHandler_RequestCounter(t *testing.T) {
	// Test that request counter increments for each request
	originalEnabled := setting.IsRouteLogEnabled
	setting.IsRouteLogEnabled = func() bool { return false }
	defer func() { setting.IsRouteLogEnabled = originalEnabled }()

	handler := NewRequestInfoHandler()

	var indices []uint64
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		record := getRequestRecord(r.Context())
		if record != nil {
			indices = append(indices, record.index)
		}
		w.WriteHeader(http.StatusOK)
	})

	middleware := handler(next)

	// Make multiple requests
	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/test", nil)
		middleware.ServeHTTP(w, req)
	}

	// Check that indices are unique and increasing
	assert.Len(t, indices, 3)
	for i := 1; i < len(indices); i++ {
		assert.Greater(t, indices[i], indices[i-1])
	}
}

func TestNewRequestInfoHandler_PanicRecovery(t *testing.T) {
	// Test that panic is properly propagated
	originalEnabled := setting.IsRouteLogEnabled
	setting.IsRouteLogEnabled = func() bool { return false }
	defer func() { setting.IsRouteLogEnabled = originalEnabled }()

	handler := NewRequestInfoHandler()

	panicMsg := "test panic"
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(panicMsg)
	})

	middleware := handler(next)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)

	// Should panic
	assert.Panics(t, func() {
		middleware.ServeHTTP(w, req)
	})
}

func TestNewRequestInfoHandler_ContextValues(t *testing.T) {
	// Test that context values are properly set
	originalEnabled := setting.IsRouteLogEnabled
	setting.IsRouteLogEnabled = func() bool { return false }
	defer func() { setting.IsRouteLogEnabled = originalEnabled }()

	handler := NewRequestInfoHandler()

	var startTime time.Time
	var reqMethod string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		record := getRequestRecord(r.Context())
		if record != nil {
			startTime = record.startTime
			reqMethod = record.request.Method
		}
		w.WriteHeader(http.StatusOK)
	})

	middleware := handler(next)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("DELETE", "/resource/123", nil)
	middleware.ServeHTTP(w, req)

	// Check that values were captured
	assert.False(t, startTime.IsZero())
	assert.Equal(t, "DELETE", reqMethod)
}

func TestNewRequestInfoHandler_ResponseBody(t *testing.T) {
	// Test that response body is properly written
	originalEnabled := setting.IsRouteLogEnabled
	setting.IsRouteLogEnabled = func() bool { return false }
	defer func() { setting.IsRouteLogEnabled = originalEnabled }()

	handler := NewRequestInfoHandler()

	responseBody := "test response body"
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(responseBody))
	})

	middleware := handler(next)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)
	middleware.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, responseBody, w.Body.String())
}
