// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"bufio"
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBufioScannerSplit_Null(t *testing.T) {
	split := BufioScannerSplit('\x00')

	tests := []struct {
		name    string
		input   []byte
		atEOF   bool
		advance int
		token   []byte
		err     bool
	}{
		{
			name:    "empty at EOF",
			input:   nil,
			atEOF:   true,
			advance: 0,
			token:   nil,
		},
		{
			name:    "empty not at EOF",
			input:   nil,
			atEOF:   false,
			advance: 0,
			token:   nil,
		},
		{
			name:    "single token with separator",
			input:   []byte("hello\x00"),
			atEOF:   false,
			advance: 6,
			token:   []byte("hello"),
		},
		{
			name:    "no separator not at EOF",
			input:   []byte("hello"),
			atEOF:   false,
			advance: 0,
			token:   nil,
		},
		{
			name:    "no separator at EOF returns rest",
			input:   []byte("hello"),
			atEOF:   true,
			advance: 5,
			token:   []byte("hello"),
		},
		{
			name:    "separator at start",
			input:   []byte("\x00hello"),
			atEOF:   false,
			advance: 1,
			token:   []byte(""),
		},
		{
			name:    "multiple separators first hit",
			input:   []byte("a\x00b\x00c"),
			atEOF:   false,
			advance: 2,
			token:   []byte("a"),
		},
		{
			name:    "empty token at EOF",
			input:   []byte(""),
			atEOF:   true,
			advance: 0,
			token:   nil,
		},
		{
			name:    "trailing no separator at EOF",
			input:   []byte("trailing"),
			atEOF:   true,
			advance: 8,
			token:   []byte("trailing"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			advance, token, err := split(tc.input, tc.atEOF)
			if tc.err {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.advance, advance)
			assert.Equal(t, tc.token, token)
		})
	}
}

func TestBufioScannerSplit_Newline(t *testing.T) {
	split := BufioScannerSplit('\n')

	input := []byte("line1\nline2\nline3")
	var tokens []string

	buf := input
	atEOF := false
	for {
		advance, token, err := split(buf, atEOF)
		assert.NoError(t, err)
		if advance == 0 && token == nil {
			if !atEOF {
				atEOF = true
				continue
			}
			break
		}
		if token != nil {
			tokens = append(tokens, string(token))
		}
		buf = buf[advance:]
		if len(buf) == 0 && atEOF {
			break
		}
	}

	assert.Equal(t, []string{"line1", "line2", "line3"}, tokens)
}

func TestBufioScannerSplit_Comma(t *testing.T) {
	split := BufioScannerSplit(',')

	var buf bytes.Buffer
	buf.WriteString("apple,banana,cherry,date")

	scanner := bufio.NewScanner(&buf)
	scanner.Split(split)

	var results []string
	for scanner.Scan() {
		results = append(results, scanner.Text())
	}
	assert.NoError(t, scanner.Err())
	assert.Equal(t, []string{"apple", "banana", "cherry", "date"}, results)
}

func TestBufioScannerSplit_WithBufioScanner(t *testing.T) {
	tests := []struct {
		name     string
		delim    byte
		input    string
		expected []string
	}{
		{
			name:     "pipe delimited",
			delim:    '|',
			input:    "a|b|c|d",
			expected: []string{"a", "b", "c", "d"},
		},
		{
			name:     "colon delimited",
			delim:    ':',
			input:    "key1:val1:key2:val2",
			expected: []string{"key1", "val1", "key2", "val2"},
		},
		{
			name:     "tab delimited",
			delim:    '\t',
			input:    "col1\tcol2\tcol3",
			expected: []string{"col1", "col2", "col3"},
		},
		{
			name:     "semicolon with empty tokens",
			delim:    ';',
			input:    ";a;;b;",
			expected: []string{"", "a", "", "b", ""},
		},
		{
			name:     "single value no delimiter",
			delim:    ',',
			input:    "solo",
			expected: []string{"solo"},
		},
		{
			name:     "empty input",
			delim:    ',',
			input:    "",
			expected: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			scanner := bufio.NewScanner(bytes.NewBufferString(tc.input))
			scanner.Split(BufioScannerSplit(tc.delim))

			var results []string
			for scanner.Scan() {
				results = append(results, scanner.Text())
			}
			assert.NoError(t, scanner.Err())
			assert.Equal(t, tc.expected, results)
		})
	}
}
