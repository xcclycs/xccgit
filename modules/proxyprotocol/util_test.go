// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package proxyprotocol

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteLocalHeader(t *testing.T) {
	// The local header should be: v2Prefix + \x20 (LOCAL command + version 2) + \x00 (fam byte) + 00 00 00 (length 0)
	expected := append(v2Prefix, '\x20', '\x00', '\x00', '\x00', '\x00')
	assert.Equal(t, expected, localHeader)

	t.Run("write to buffer succeeds", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := WriteLocalHeader(buf)
		require.NoError(t, err)
		assert.Equal(t, expected, buf.Bytes())
		assert.Equal(t, len(expected), buf.Len())
	})

	t.Run("write to buffer multiple times appends correctly", func(t *testing.T) {
		buf := &bytes.Buffer{}
		err := WriteLocalHeader(buf)
		require.NoError(t, err)
		err = WriteLocalHeader(buf)
		require.NoError(t, err)
		assert.Equal(t, 2*len(expected), buf.Len())
		assert.Equal(t, append(expected, expected...), buf.Bytes())
	})
}

func TestV1PrefixConstants(t *testing.T) {
	assert.Equal(t, []byte("PROXY "), v1Prefix)
	assert.Equal(t, 6, v1PrefixLen)
	assert.Equal(t, len(v1Prefix), v1PrefixLen)
}

func TestV2PrefixConstants(t *testing.T) {
	// V2 signature: \x0D\x0A\x0D\x0A\x00\x0D\x0A\x51\x55\x49\x54\x0A
	expectedV2 := []byte{0x0D, 0x0A, 0x0D, 0x0A, 0x00, 0x0D, 0x0A, 0x51, 0x55, 0x49, 0x54, 0x0A}
	assert.Equal(t, expectedV2, v2Prefix)
	assert.Equal(t, 12, v2PrefixLen)
	assert.Equal(t, len(v2Prefix), v2PrefixLen)
}
