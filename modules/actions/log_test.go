// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFormatLog(t *testing.T) {
	tests := []struct {
		name      string
		timestamp time.Time
		content   string
		expected  string
	}{
		{
			name:      "basic format",
			timestamp: time.Date(2024, 1, 15, 10, 30, 45, 123456789, time.UTC),
			content:   "Build started",
			expected:  "2024-01-15T10:30:45.1234567Z Build started",
		},
		{
			name:      "content with newlines should be escaped",
			timestamp: time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC),
			content:   "line1\nline2\nline3",
			expected:  "2024-01-15T10:30:45.0000000Z line1\\nline2\\nline3",
		},
		{
			name:      "empty content",
			timestamp: time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC),
			content:   "",
			expected:  "2024-01-15T10:30:45.0000000Z ",
		},
		{
			name:      "content exactly at max line size",
			timestamp: time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC),
			content:   strings.Repeat("a", MaxLineSize),
			expected:  "2024-01-15T10:30:45.0000000Z " + strings.Repeat("a", MaxLineSize),
		},
		{
			name:      "content exceeding max line size should be truncated",
			timestamp: time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC),
			content:   strings.Repeat("a", MaxLineSize+100),
			expected:  "2024-01-15T10:30:45.0000000Z " + strings.Repeat("a", MaxLineSize),
		},
		{
			name:      "non-UTC timezone should be converted to UTC",
			timestamp: time.Date(2024, 1, 15, 18, 30, 45, 0, time.FixedZone("CST", 8*3600)),
			content:   "test",
			expected:  "2024-01-15T10:30:45.0000000Z test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatLog(tt.timestamp, tt.content)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParseLog(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		wantTimestamp time.Time
		wantContent   string
		wantErr       bool
	}{
		{
			name:          "valid log line",
			input:         "2024-01-15T10:30:45.1234567Z Build started",
			wantTimestamp: time.Date(2024, 1, 15, 10, 30, 45, 123456700, time.UTC),
			wantContent:   "Build started",
			wantErr:       false,
		},
		{
			name:          "empty content",
			input:         "2024-01-15T10:30:45.0000000Z ",
			wantTimestamp: time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC),
			wantContent:   "",
			wantErr:       false,
		},
		{
			name:          "content with escaped newlines",
			input:         "2024-01-15T10:30:45.0000000Z line1\\nline2",
			wantTimestamp: time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC),
			wantContent:   "line1\\nline2",
			wantErr:       false,
		},
		{
			name:        "missing space separator",
			input:       "2024-01-15T10:30:45.0000000Z",
			wantErr:     true,
			wantContent: "",
		},
		{
			name:        "empty string",
			input:       "",
			wantErr:     true,
			wantContent: "",
		},
		{
			name:        "invalid timestamp format",
			input:       "invalid-timestamp some content",
			wantErr:     true,
			wantContent: "",
		},
		{
			name:          "content with special characters",
			input:         "2024-01-15T10:30:45.0000000Z error: something went wrong! @#$%",
			wantTimestamp: time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC),
			wantContent:   "error: something went wrong! @#$%",
			wantErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			timestamp, content, err := ParseLog(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantTimestamp, timestamp)
			assert.Equal(t, tt.wantContent, content)
		})
	}
}

func TestFormatLogAndParseLogRoundTrip(t *testing.T) {
	tests := []struct {
		name      string
		timestamp time.Time
		content   string
	}{
		{
			name:      "normal content",
			timestamp: time.Date(2024, 1, 15, 10, 30, 45, 123456789, time.UTC),
			content:   "Build succeeded",
		},
		{
			name:      "content with special chars",
			timestamp: time.Date(2024, 6, 20, 15, 45, 30, 500000000, time.UTC),
			content:   "Test passed: assert.Equal(t, expected, actual)",
		},
		{
			name:      "empty content",
			timestamp: time.Date(2024, 12, 31, 23, 59, 59, 999999999, time.UTC),
			content:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatted := FormatLog(tt.timestamp, tt.content)
			parsedTimestamp, parsedContent, err := ParseLog(formatted)
			assert.NoError(t, err)
			// Note: timestamp precision is reduced to 100ns in the format
			assert.Equal(t, tt.timestamp.UTC().Format(timeFormat), parsedTimestamp.Format(timeFormat))
			// For content with newlines, the escaped version is preserved
			if !strings.Contains(tt.content, "\n") {
				assert.Equal(t, tt.content, parsedContent)
			}
		})
	}
}
