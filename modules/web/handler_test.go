// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"

	"gitea.dev/modules/web/types"
)

func TestResponseWriter(t *testing.T) {
	testCases := []struct {
		name           string
		writeBody      bool
		writeHeader    bool
		headerCode     int
		body           string
		expectedStatus int
	}{
		{
			name:           "write body without header",
			writeBody:      true,
			writeHeader:    false,
			body:           "test",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "write header only",
			writeBody:      false,
			writeHeader:    true,
			headerCode:     http.StatusNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "write header then body",
			writeBody:      true,
			writeHeader:    true,
			headerCode:     http.StatusCreated,
			body:           "created",
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "no write",
			writeBody:      false,
			writeHeader:    false,
			expectedStatus: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			rw := &responseWriter{respWriter: recorder}

			if tc.writeHeader {
				rw.WriteHeader(tc.headerCode)
			}
			if tc.writeBody {
				rw.Write([]byte(tc.body))
			}

			assert.Equal(t, tc.expectedStatus, rw.WrittenStatus())
			if tc.writeBody {
				assert.Equal(t, tc.body, recorder.Body.String())
			}
		})
	}
}

func TestResponseWriterHijack(t *testing.T) {
	recorder := httptest.NewRecorder()
	rw := &responseWriter{respWriter: recorder}

	_, _, err := rw.Hijack()
	assert.Error(t, err)
	assert.Equal(t, http.ErrNotSupported, err)
}

func TestHasResponseBeenWritten(t *testing.T) {
	recorder := httptest.NewRecorder()
	rw := &responseWriter{respWriter: recorder}

	argsIn := []reflect.Value{reflect.ValueOf(rw)}
	assert.False(t, hasResponseBeenWritten(argsIn))

	rw.WriteHeader(http.StatusOK)
	assert.True(t, hasResponseBeenWritten(argsIn))
}

func TestRegisterResponseStatusProvider(t *testing.T) {
	type testType struct{}

	RegisterResponseStatusProvider[testType](func(req *http.Request) types.ResponseStatusProvider {
		return &responseWriter{}
	})

	_, exists := responseStatusProviders[reflect.TypeFor[testType]()]
	assert.True(t, exists)
}