// Copyright 2022 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package filebuffer

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFileBackedBuffer(t *testing.T) {
	cases := []struct {
		MaxMemorySize int
		Data          string
	}{
		{5, "test"},
		{5, "testtest"},
	}

	for _, c := range cases {
		buf := New(c.MaxMemorySize, t.TempDir())
		_, err := io.Copy(buf, strings.NewReader(c.Data))
		assert.NoError(t, err)

		assert.EqualValues(t, len(c.Data), buf.Size())

		data, err := io.ReadAll(buf)
		assert.NoError(t, err)
		assert.Equal(t, c.Data, string(data))

		assert.NoError(t, buf.Close())
	}
}

func TestFileBackedBuffer_WriteAfterRead(t *testing.T) {
	buf := New(100, t.TempDir())
	_, err := buf.Write([]byte("hello"))
	assert.NoError(t, err)

	// read triggers switchToReader
	data, err := io.ReadAll(buf)
	assert.NoError(t, err)
	assert.Equal(t, "hello", string(data))

	// write after read should error
	_, err = buf.Write([]byte("world"))
	assert.Equal(t, ErrWriteAfterRead, err)

	assert.NoError(t, buf.Close())
}

func TestFileBackedBuffer_Seek(t *testing.T) {
	buf := New(100, t.TempDir())
	_, err := buf.Write([]byte("hello world"))
	assert.NoError(t, err)

	// seek to beginning
	off, err := buf.Seek(0, io.SeekStart)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), off)

	data, err := io.ReadAll(buf)
	assert.NoError(t, err)
	assert.Equal(t, "hello world", string(data))

	assert.NoError(t, buf.Close())
}

func TestFileBackedBuffer_ReadAt(t *testing.T) {
	buf := New(100, t.TempDir())
	_, err := buf.Write([]byte("hello world"))
	assert.NoError(t, err)

	p := make([]byte, 5)
	n, err := buf.ReadAt(p, 6)
	assert.NoError(t, err)
	assert.Equal(t, 5, n)
	assert.Equal(t, "world", string(p))

	assert.NoError(t, buf.Close())
}

func TestFileBackedBuffer_Empty(t *testing.T) {
	buf := New(100, t.TempDir())
	assert.Equal(t, int64(0), buf.Size())

	data, err := io.ReadAll(buf)
	assert.NoError(t, err)
	assert.Empty(t, data)

	assert.NoError(t, buf.Close())
}

func TestFileBackedBuffer_CloseWithoutFile(t *testing.T) {
	buf := New(100, t.TempDir())
	// data fits in memory, no file created
	_, err := buf.Write([]byte("small"))
	assert.NoError(t, err)
	// Close should succeed even though no temp file was created
	assert.NoError(t, buf.Close())
}
