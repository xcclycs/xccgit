// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"bufio"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBufioScannerSplit(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		scanner := bufio.NewScanner(strings.NewReader(""))
		scanner.Split(BufioScannerSplit('|'))
		assert.False(t, scanner.Scan())
		assert.NoError(t, scanner.Err())
	})

	t.Run("single segment without delimiter", func(t *testing.T) {
		scanner := bufio.NewScanner(strings.NewReader("hello"))
		scanner.Split(BufioScannerSplit('|'))
		require.True(t, scanner.Scan())
		assert.Equal(t, "hello", scanner.Text())
		assert.False(t, scanner.Scan())
		assert.NoError(t, scanner.Err())
	})

	t.Run("multiple segments split by delimiter", func(t *testing.T) {
		scanner := bufio.NewScanner(strings.NewReader("a|b|c"))
		scanner.Split(BufioScannerSplit('|'))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		assert.NoError(t, scanner.Err())
		assert.Equal(t, []string{"a", "b", "c"}, tokens)
	})

	t.Run("trailing delimiter does not yield trailing empty token", func(t *testing.T) {
		// The split function consumes the delimiter as part of advance,
		// so at EOF the empty remainder does not produce a final token.
		scanner := bufio.NewScanner(strings.NewReader("a|"))
		scanner.Split(BufioScannerSplit('|'))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		assert.NoError(t, scanner.Err())
		assert.Equal(t, []string{"a"}, tokens)
	})

	t.Run("leading and consecutive delimiters yield empty tokens", func(t *testing.T) {
		scanner := bufio.NewScanner(strings.NewReader("||"))
		scanner.Split(BufioScannerSplit('|'))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		assert.NoError(t, scanner.Err())
		assert.Equal(t, []string{"", ""}, tokens)
	})

	t.Run("consecutive delimiters in middle yield empty token", func(t *testing.T) {
		scanner := bufio.NewScanner(strings.NewReader("a||b"))
		scanner.Split(BufioScannerSplit('|'))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		assert.NoError(t, scanner.Err())
		assert.Equal(t, []string{"a", "", "b"}, tokens)
	})

	t.Run("single delimiter produces one empty token", func(t *testing.T) {
		scanner := bufio.NewScanner(strings.NewReader("|"))
		scanner.Split(BufioScannerSplit('|'))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		assert.NoError(t, scanner.Err())
		assert.Equal(t, []string{""}, tokens)
	})

	t.Run("delimiter can be any byte like semicolon", func(t *testing.T) {
		scanner := bufio.NewScanner(strings.NewReader("x;y;z"))
		scanner.Split(BufioScannerSplit(';'))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		assert.NoError(t, scanner.Err())
		assert.Equal(t, []string{"x", "y", "z"}, tokens)
	})
}
