// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"bufio"
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBufioScannerSplit(t *testing.T) {
	t.Run("split on newline", func(t *testing.T) {
		scanner := bufio.NewScanner(bytes.NewBufferString("a\nb\nc"))
		scanner.Split(BufioScannerSplit('\n'))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		assert.NoError(t, scanner.Err())
		assert.Equal(t, []string{"a", "b", "c"}, tokens)
	})

	t.Run("split on comma", func(t *testing.T) {
		scanner := bufio.NewScanner(bytes.NewBufferString("a,b,c,"))
		scanner.Split(BufioScannerSplit(','))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		assert.NoError(t, scanner.Err())
		assert.Equal(t, []string{"a", "b", "c"}, tokens)
	})

	t.Run("no trailing delimiter", func(t *testing.T) {
		scanner := bufio.NewScanner(bytes.NewBufferString("a|b|c"))
		scanner.Split(BufioScannerSplit('|'))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		assert.NoError(t, scanner.Err())
		assert.Equal(t, []string{"a", "b", "c"}, tokens)
	})

	t.Run("single token no delimiter", func(t *testing.T) {
		scanner := bufio.NewScanner(bytes.NewBufferString("hello"))
		scanner.Split(BufioScannerSplit('\n'))
		assert.True(t, scanner.Scan())
		assert.Equal(t, "hello", scanner.Text())
		assert.False(t, scanner.Scan())
		assert.NoError(t, scanner.Err())
	})

	t.Run("empty input", func(t *testing.T) {
		scanner := bufio.NewScanner(bytes.NewBufferString(""))
		scanner.Split(BufioScannerSplit('\n'))
		assert.False(t, scanner.Scan())
		assert.NoError(t, scanner.Err())
	})

	t.Run("only delimiters yield empty tokens", func(t *testing.T) {
		scanner := bufio.NewScanner(bytes.NewBufferString(",,,"))
		scanner.Split(BufioScannerSplit(','))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		assert.NoError(t, scanner.Err())
		assert.Equal(t, []string{"", "", ""}, tokens)
	})
}
