// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package charset

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestDetectEncoding(t *testing.T) {
	testCases := []struct {
		name     string
		content  []byte
		expected string
	}{
		{
			name:     "empty content",
			content:  []byte{},
			expected: "UTF-8",
		},
		{
			name:     "valid UTF-8",
			content:  []byte("hello world"),
			expected: "UTF-8",
		},
		{
			name:     "UTF-8 with BOM",
			content:  []byte{'\xef', '\xbb', '\xbf', 'h', 'e', 'l', 'l', 'o'},
			expected: "UTF-8",
		},
		{
			name:     "UTF-8 with Chinese",
			content:  []byte("你好世界"),
			expected: "UTF-8",
		},
		{
			name:     "incomplete UTF-8 character at end",
			content:  []byte("hello \xef\xbf"),
			expected: "UTF-8",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			encoding, err := DetectEncoding(tc.content)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, encoding)
		})
	}
}

func TestMaybeRemoveBOM(t *testing.T) {
	utf8BOM := []byte{'\xef', '\xbb', '\xbf'}
	testCases := []struct {
		name         string
		content      []byte
		keepBOM      bool
		expected     []byte
	}{
		{
			name:         "empty content",
			content:      []byte{},
			keepBOM:      false,
			expected:     []byte{},
		},
		{
			name:         "content without BOM",
			content:      []byte("hello"),
			keepBOM:      false,
			expected:     []byte("hello"),
		},
		{
			name:         "content with BOM, remove it",
			content:      append(utf8BOM, []byte("hello")...),
			keepBOM:      false,
			expected:     []byte("hello"),
		},
		{
			name:         "content with BOM, keep it",
			content:      append(utf8BOM, []byte("hello")...),
			keepBOM:      true,
			expected:     append(utf8BOM, []byte("hello")...),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := maybeRemoveBOM(tc.content, ConvertOpts{KeepBOM: tc.keepBOM})
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestToUTF8(t *testing.T) {
	utf8BOM := []byte{'\xef', '\xbb', '\xbf'}
	testCases := []struct {
		name         string
		content      []byte
		opts         ConvertOpts
		expected     []byte
	}{
		{
			name:     "empty content",
			content:  []byte{},
			opts:     ConvertOpts{},
			expected: []byte{},
		},
		{
			name:     "valid UTF-8",
			content:  []byte("hello"),
			opts:     ConvertOpts{},
			expected: []byte("hello"),
		},
		{
			name:         "UTF-8 with BOM",
			content:      append(utf8BOM, []byte("hello")...),
			opts:         ConvertOpts{},
			expected:     []byte("hello"),
		},
		{
			name:         "UTF-8 with BOM, keep BOM",
			content:      append(utf8BOM, []byte("hello")...),
			opts:         ConvertOpts{KeepBOM: true},
			expected:     append(utf8BOM, []byte("hello")...),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ToUTF8(tc.content, tc.opts)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestToUTF8DropErrors(t *testing.T) {
	testCases := []struct {
		name     string
		content  []byte
	}{
		{
			name:     "valid UTF-8",
			content:  []byte("hello"),
		},
		{
			name:     "invalid UTF-8 replaced with space",
			content:  []byte("hello \xff world"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ToUTF8DropErrors(tc.content)
			assert.True(t, utf8.Valid(result))
		})
	}
}

func TestToUTF8WithFallback(t *testing.T) {
	testCases := []struct {
		name     string
		content  []byte
		opts     ConvertOpts
		expected []byte
	}{
		{
			name:     "empty content",
			content:  []byte{},
			opts:     ConvertOpts{},
			expected: []byte{},
		},
		{
			name:     "valid UTF-8",
			content:  []byte("hello"),
			opts:     ConvertOpts{},
			expected: []byte("hello"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ToUTF8WithFallback(tc.content, tc.opts)
			assert.True(t, utf8.Valid(result))
			assert.Equal(t, tc.expected, result)
		})
	}
}