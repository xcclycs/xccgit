// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"bufio"
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestBufioScannerSplit verifies the split function used to tokenize nul-delimited
// output (for example `git diff-tree` and `git merge-tree` streams). The scanner
// is invoked in tight loops during merge preparation, so the token boundaries and
// atEOF handling must be exact to avoid losing file paths.
func TestBufioScannerSplit(t *testing.T) {
	split := BufioScannerSplit(0)

	t.Run("empty data at EOF yields no token", func(t *testing.T) {
		adv, tok, err := split(nil, true)
		assert.NoError(t, err)
		assert.Equal(t, 0, adv)
		assert.Nil(t, tok)
	})

	t.Run("empty data not at EOF requests more data", func(t *testing.T) {
		adv, tok, err := split(nil, false)
		assert.NoError(t, err)
		assert.Equal(t, 0, adv)
		assert.Nil(t, tok)
	})

	t.Run("single token terminated by separator", func(t *testing.T) {
		adv, tok, err := split([]byte("hello\x00"), false)
		assert.NoError(t, err)
		assert.Equal(t, 6, adv)
		assert.Equal(t, []byte("hello"), tok)
	})

	t.Run("multiple tokens - first one is returned with advance past separator", func(t *testing.T) {
		adv, tok, err := split([]byte("abc\x00def\x00"), false)
		assert.NoError(t, err)
		assert.Equal(t, 4, adv)
		assert.Equal(t, []byte("abc"), tok)
	})

	t.Run("data without separator at EOF is returned whole", func(t *testing.T) {
		adv, tok, err := split([]byte("no-separator"), true)
		assert.NoError(t, err)
		assert.Equal(t, len("no-separator"), adv)
		assert.Equal(t, []byte("no-separator"), tok)
	})

	t.Run("data without separator not at EOF requests more data", func(t *testing.T) {
		adv, tok, err := split([]byte("partial"), false)
		assert.NoError(t, err)
		assert.Equal(t, 0, adv)
		assert.Nil(t, tok)
	})

	t.Run("empty token between two separators", func(t *testing.T) {
		adv, tok, err := split([]byte("\x00next"), false)
		assert.NoError(t, err)
		assert.Equal(t, 1, adv)
		assert.Equal(t, []byte(""), tok)
	})
}

// TestBufioScannerSplitIntegration drives a real bufio.Scanner over a nul-delimited
// payload to confirm the splitter composes correctly with the scanner's buffering.
// This is the exact code path used by services/pull/merge_prepare.go.
func TestBufioScannerSplitIntegration(t *testing.T) {
	paths := []string{
		"cmd/gitea/main.go",
		"modules/util/buffer.go",
		"routers/web/repo/view.go",
	}
	var payload bytes.Buffer
	for _, p := range paths {
		payload.WriteString(p)
		payload.WriteByte(0)
	}

	scanner := bufio.NewScanner(&payload)
	scanner.Split(BufioScannerSplit(0))

	var got []string
	for scanner.Scan() {
		got = append(got, scanner.Text())
	}
	assert.NoError(t, scanner.Err())
	assert.Equal(t, paths, got)
}
