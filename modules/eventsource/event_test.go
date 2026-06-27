// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package eventsource

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWrapNewlines(t *testing.T) {
	testCases := []struct {
		name     string
		prefix   []byte
		value    []byte
		expected string
	}{
		{
			name:     "empty value",
			prefix:   []byte("data: "),
			value:    []byte{},
			expected: "",
		},
		{
			name:     "single line",
			prefix:   []byte("data: "),
			value:    []byte("hello"),
			expected: "data: hello\n",
		},
		{
			name:     "multiple lines",
			prefix:   []byte("data: "),
			value:    []byte("line1\nline2\nline3"),
			expected: "data: line1\ndata: line2\ndata: line3\n",
		},
		{
			name:     "trailing newline",
			prefix:   []byte("data: "),
			value:    []byte("line1\n"),
			expected: "data: line1\ndata: \n",
		},
		{
			name:     "empty prefix",
			prefix:   []byte{},
			value:    []byte("hello"),
			expected: "hello\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			n, err := wrapNewlines(&buf, tc.prefix, tc.value)
			assert.NoError(t, err)
			assert.Equal(t, int64(len(tc.expected)), n)
			assert.Equal(t, tc.expected, buf.String())
		})
	}
}

func TestEventWriteTo(t *testing.T) {
	testCases := []struct {
		name     string
		event    *Event
		expected string
	}{
		{
			name: "empty event",
			event: &Event{
				Name:   "",
				Data:   nil,
				ID:     "",
				Retry:  0,
			},
			expected: "\n",
		},
		{
			name: "event with name",
			event: &Event{
				Name:   "test",
				Data:   nil,
				ID:     "",
				Retry:  0,
			},
			expected: "event: test\n\n",
		},
		{
			name: "event with string data",
			event: &Event{
				Name:   "",
				Data:   "hello",
				ID:     "",
				Retry:  0,
			},
			expected: "data: hello\n\n",
		},
		{
			name: "event with bytes data",
			event: &Event{
				Name:   "",
				Data:   []byte("world"),
				ID:     "",
				Retry:  0,
			},
			expected: "data: world\n\n",
		},
		{
			name: "event with JSON data",
			event: &Event{
				Name:   "",
				Data:   map[string]string{"key": "value"},
				ID:     "",
				Retry:  0,
			},
			expected: "data: {\"key\":\"value\"}\n\n",
		},
		{
			name: "event with ID",
			event: &Event{
				Name:   "",
				Data:   nil,
				ID:     "123",
				Retry:  0,
			},
			expected: "id: 123\n\n",
		},
		{
			name: "event with retry",
			event: &Event{
				Name:   "",
				Data:   nil,
				ID:     "",
				Retry:  5 * time.Second,
			},
			expected: "retry: 5000\n\n",
		},
		{
			name: "full event",
			event: &Event{
				Name:   "message",
				Data:   "hello world",
				ID:     "456",
				Retry:  10 * time.Second,
			},
			expected: "event: message\ndata: hello world\nid: 456\nretry: 10000\n\n",
		},
		{
			name: "event with multi-line data",
			event: &Event{
				Name:   "",
				Data:   "line1\nline2",
				ID:     "",
				Retry:  0,
			},
			expected: "data: line1\ndata: line2\n\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			n, err := tc.event.WriteTo(&buf)
			assert.NoError(t, err)
			assert.Equal(t, int64(len(tc.expected)), n)
			assert.Equal(t, tc.expected, buf.String())
		})
	}
}