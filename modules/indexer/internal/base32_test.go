// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBase36(t *testing.T) {
	tests := []struct {
		name  string
		input int64
		want  string
	}{
		{
			name:  "zero",
			input: 0,
			want:  "0",
		},
		{
			name:  "positive small",
			input: 1,
			want:  "1",
		},
		{
			name:  "positive medium",
			input: 62,
			want:  "1q",
		},
		{
			name:  "positive larger",
			input: 100,
			want:  "2s",
		},
		{
			name:  "max int64",
			input: 9223372036854775807,
			want:  "1y2p0ij32e8e7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Base36(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseBase36(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{
			name:    "zero",
			input:   "0",
			want:    0,
			wantErr: false,
		},
		{
			name:    "positive small",
			input:   "1",
			want:    1,
			wantErr: false,
		},
		{
			name:    "positive medium",
			input:   "1q",
			want:    62,
			wantErr: false,
		},
		{
			name:    "positive larger",
			input:   "2s",
			want:    100,
			wantErr: false,
		},
		{
			name:    "uppercase letters",
			input:   "1Q",
			want:    62,
			wantErr: false,
		},
		{
			name:    "invalid character",
			input:   "1@",
			want:    0,
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			want:    0,
			wantErr: true,
		},
		{
			name:    "non-alphanumeric",
			input:   "123-abc",
			want:    0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseBase36(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}