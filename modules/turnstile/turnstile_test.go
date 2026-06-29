// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package turnstile

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrorCodeString(t *testing.T) {
	tests := []struct {
		name  string
		err   ErrorCode
		want  string
	}{
		{
			name:  "missing-input-secret",
			err:   "missing-input-secret",
			want:  "The secret parameter was not passed.",
		},
		{
			name:  "invalid-input-secret",
			err:   "invalid-input-secret",
			want:  "The secret parameter was invalid or did not exist.",
		},
		{
			name:  "missing-input-response",
			err:   "missing-input-response",
			want:  "The response parameter was not passed.",
		},
		{
			name:  "invalid-input-response",
			err:   "invalid-input-response",
			want:  "The response parameter is invalid or has expired.",
		},
		{
			name:  "bad-request",
			err:   "bad-request",
			want:  "The request was rejected because it was malformed.",
		},
		{
			name:  "timeout-or-duplicate",
			err:   "timeout-or-duplicate",
			want:  "The response parameter has already been validated before.",
		},
		{
			name:  "internal-error",
			err:   "internal-error",
			want:  "An internal error happened while validating the response. The request can be retried.",
		},
		{
			name:  "unknown error",
			err:   "unknown-error-code",
			want:  "unknown-error-code",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.String()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestErrorCodeError(t *testing.T) {
	tests := []struct {
		name  string
		err   ErrorCode
		want  string
	}{
		{
			name:  "missing-input-secret",
			err:   "missing-input-secret",
			want:  "The secret parameter was not passed.",
		},
		{
			name:  "invalid-input-secret",
			err:   "invalid-input-secret",
			want:  "The secret parameter was invalid or did not exist.",
		},
		{
			name:  "unknown error",
			err:   "unknown-error-code",
			want:  "unknown-error-code",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Error()
			assert.Equal(t, tt.want, got)
		})
	}
}