// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package routing

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gitea.dev/modules/log"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/web/types"

	"github.com/stretchr/testify/assert"
)

func TestLogPrinter_StartEvent(t *testing.T) {
	// Test that StartEvent logs correctly when trace level is enabled
	logger := log.GetLogger("test")
	req := httptest.NewRequest("GET", "/test/path", nil)
	req.RemoteAddr = "127.0.0.1:1234"

	record := &requestRecord{
		index:     1,
		startTime: time.Now(),
		request:   req,
	}

	printer := logPrinter(logger)
	// Should not panic when called with StartEvent
	assert.NotPanics(t, func() {
		printer(StartEvent, record)
	})
}

func TestLogPrinter_StillExecutingEvent(t *testing.T) {
	logger := log.GetLogger("test")
	req := httptest.NewRequest("POST", "/api/endpoint", nil)
	req.RemoteAddr = "192.168.1.1:8080"

	w := httptest.NewRecorder()
	record := &requestRecord{
		index:      2,
		startTime:  time.Now().Add(-5 * time.Second), // Started 5 seconds ago
		request:    req,
		respWriter: w,
		funcInfo:   &FuncInfo{shortName: "testHandler"},
	}

	printer := logPrinter(logger)
	// Should not panic when called with StillExecutingEvent
	assert.NotPanics(t, func() {
		printer(StillExecutingEvent, record)
	})
}

func TestLogPrinter_StillExecutingEvent_LongPolling(t *testing.T) {
	logger := log.GetLogger("test")
	req := httptest.NewRequest("GET", "/user/events", nil)
	req.RemoteAddr = "10.0.0.1:9000"

	w := httptest.NewRecorder()
	record := &requestRecord{
		index:         3,
		startTime:     time.Now().Add(-10 * time.Second),
		request:       req,
		respWriter:    w,
		funcInfo:      &FuncInfo{shortName: "eventsHandler"},
		isLongPolling: true,
	}

	printer := logPrinter(logger)
	// Should not panic when called with StillExecutingEvent for long polling
	assert.NotPanics(t, func() {
		printer(StillExecutingEvent, record)
	})
}

func TestLogPrinter_EndEvent_Success(t *testing.T) {
	logger := log.GetLogger("test")
	req := httptest.NewRequest("GET", "/repo/view", nil)
	req.RemoteAddr = "localhost:3000"

	w := httptest.NewRecorder()
	w.WriteHeader(http.StatusOK)

	record := &requestRecord{
		index:      4,
		startTime:  time.Now().Add(-100 * time.Millisecond),
		request:    req,
		respWriter: &mockResponseStatusProvider{status: http.StatusOK},
		funcInfo:   &FuncInfo{shortName: "repoView"},
	}

	printer := logPrinter(logger)
	// Should not panic when called with EndEvent
	assert.NotPanics(t, func() {
		printer(EndEvent, record)
	})
}

func TestLogPrinter_EndEvent_Panic(t *testing.T) {
	logger := log.GetLogger("test")
	req := httptest.NewRequest("GET", "/panic/path", nil)
	req.RemoteAddr = "localhost:3000"

	w := httptest.NewRecorder()

	record := &requestRecord{
		index:      5,
		startTime:  time.Now().Add(-50 * time.Millisecond),
		request:    req,
		respWriter: w,
		funcInfo:   &FuncInfo{shortName: "panicHandler"},
		panicError: assert.AnError,
	}

	printer := logPrinter(logger)
	// Should not panic when called with EndEvent and panic error
	assert.NotPanics(t, func() {
		printer(EndEvent, record)
	})
}

func TestLogPrinter_EndEvent_UnknownHandler(t *testing.T) {
	logger := log.GetLogger("test")
	req := httptest.NewRequest("DELETE", "/unknown", nil)
	req.RemoteAddr = "localhost:3000"

	w := httptest.NewRecorder()

	record := &requestRecord{
		index:      6,
		startTime:  time.Now(),
		request:    req,
		respWriter: w,
		funcInfo:   nil, // Unknown handler
	}

	printer := logPrinter(logger)
	// Should not panic when called with EndEvent and unknown handler
	assert.NotPanics(t, func() {
		printer(EndEvent, record)
	})
}

// mockResponseStatusProvider implements ResponseStatusProvider for testing
type mockResponseStatusProvider struct {
	status int
}

func (m *mockResponseStatusProvider) WrittenStatus() int {
	return m.status
}

var _ types.ResponseStatusProvider = &mockResponseStatusProvider{}
