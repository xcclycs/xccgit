// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package routing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitea.dev/modules/log"

	"github.com/stretchr/testify/assert"
)

func TestGetRequestRecordInfo_NoRecord(t *testing.T) {
	// Test when there's no record in context
	ctx := context.Background()

	ret := GetRequestRecordInfo(ctx)
	assert.False(t, ret.HasRecord)
	assert.False(t, ret.IsLongPolling)
}

func TestGetRequestRecordInfo_WithRecord(t *testing.T) {
	// Test when there's a record in context
	req := httptest.NewRequest("GET", "/test", nil)
	record := &requestRecord{
		index:         1,
		isLongPolling: false,
	}
	ctx := context.WithValue(req.Context(), contextKey, record)

	ret := GetRequestRecordInfo(ctx)
	assert.True(t, ret.HasRecord)
	assert.False(t, ret.IsLongPolling)
}

func TestGetRequestRecordInfo_WithLongPolling(t *testing.T) {
	// Test when there's a long polling record in context
	req := httptest.NewRequest("GET", "/user/events", nil)
	record := &requestRecord{
		index:         2,
		isLongPolling: true,
	}
	ctx := context.WithValue(req.Context(), contextKey, record)

	ret := GetRequestRecordInfo(ctx)
	assert.True(t, ret.HasRecord)
	assert.True(t, ret.IsLongPolling)
}

func TestMarkLongPolling(t *testing.T) {
	// Test that MarkLongPolling middleware correctly marks a request
	req := httptest.NewRequest("GET", "/user/events", nil)
	w := httptest.NewRecorder()

	// Create a record and add it to the context
	record := &requestRecord{
		index:         3,
		isLongPolling: false,
		logLevel:      log.INFO,
	}
	ctx := context.WithValue(req.Context(), contextKey, record)
	req = req.WithContext(ctx)

	// Create a handler that checks if the request was marked as long polling
	var handlerCalled bool
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		rec := getRequestRecord(r.Context())
		assert.NotNil(t, rec)
		assert.True(t, rec.isLongPolling)
	})

	// Apply the middleware
	middleware := MarkLongPolling()
	wrappedHandler := middleware(handler)
	wrappedHandler.ServeHTTP(w, req)

	assert.True(t, handlerCalled)
	assert.True(t, record.isLongPolling)
}

func TestMarkLogLevelTrace_NoRecord(t *testing.T) {
	// Test that MarkLogLevelTrace doesn't panic when there's no record
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	assert.NotPanics(t, func() {
		MarkLogLevelTrace(w, req)
	})
}

func TestMarkLogLevelTrace_WithRecord(t *testing.T) {
	// Test that MarkLogLevelTrace correctly sets the log level
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	record := &requestRecord{
		index:    4,
		logLevel: log.INFO,
	}
	ctx := context.WithValue(req.Context(), contextKey, record)
	req = req.WithContext(ctx)

	MarkLogLevelTrace(w, req)
	assert.Equal(t, log.TRACE, record.logLevel)
}

func TestRecordFuncInfo_NoRecord(t *testing.T) {
	// Test RecordFuncInfo when there's no record in context
	ctx := context.Background()
	funcInfo := &FuncInfo{shortName: "testFunc"}

	// Should not panic
	end := RecordFuncInfo(ctx, funcInfo)
	assert.NotNil(t, end)
	assert.NotPanics(t, func() {
		end()
	})
}

func TestRecordFuncInfo_WithRecord(t *testing.T) {
	// Test RecordFuncInfo when there's a record in context
	req := httptest.NewRequest("GET", "/test", nil)
	record := &requestRecord{}
	ctx := context.WithValue(req.Context(), contextKey, record)

	funcInfo := &FuncInfo{shortName: "testFunc"}

	end := RecordFuncInfo(ctx, funcInfo)
	assert.NotNil(t, end)

	// Check that the funcInfo was recorded
	assert.Equal(t, funcInfo, record.funcInfo)

	// Call end function
	assert.NotPanics(t, func() {
		end()
	})
}

func TestGetRequestRecord(t *testing.T) {
	// Test getRequestRecord helper function
	t.Run("no record", func(t *testing.T) {
		ctx := context.Background()
		record := getRequestRecord(ctx)
		assert.Nil(t, record)
	})

	t.Run("with record", func(t *testing.T) {
		expectedRecord := &requestRecord{index: 100}
		ctx := context.WithValue(context.Background(), contextKey, expectedRecord)
		record := getRequestRecord(ctx)
		assert.Equal(t, expectedRecord, record)
	})

	t.Run("wrong type", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), contextKey, "not a record")
		record := getRequestRecord(ctx)
		assert.Nil(t, record)
	})
}
