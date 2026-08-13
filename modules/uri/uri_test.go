// Copyright 2020 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package uri

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadURI(t *testing.T) {
	p, err := filepath.Abs("./uri.go")
	assert.NoError(t, err)
	f, err := Open("file://" + p)
	assert.NoError(t, err)
	require.NotNil(t, f)
	f.Close()
}

func TestOpenUnsupportedScheme(t *testing.T) {
	_, err := Open("ftp://example.com/x")
	require.Error(t, err)
	var e ErrURISchemeNotSupported
	assert.ErrorAs(t, err, &e)
	assert.Equal(t, "ftp", e.Scheme)
	assert.Contains(t, err.Error(), "ftp")
}

func TestOpenMalformedURI(t *testing.T) {
	// missing scheme separator
	_, err := Open("://bad")
	assert.Error(t, err)
}

func TestOpenFileMissing(t *testing.T) {
	_, err := Open("file:///this/file/does/not/exist-xyz.txt")
	assert.Error(t, err)
}

func TestOpenCaseInsensitiveScheme(t *testing.T) {
	p, err := filepath.Abs("./uri.go")
	require.NoError(t, err)
	f, err := Open("FILE://" + p)
	assert.NoError(t, err)
	require.NotNil(t, f)
	f.Close()
}
