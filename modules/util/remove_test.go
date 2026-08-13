// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemove(t *testing.T) {
	t.Run("removes an existing file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "f.txt")
		require.NoError(t, os.WriteFile(path, []byte("x"), 0o644))

		assert.NoError(t, Remove(path))
		_, err := os.Stat(path)
		assert.True(t, os.IsNotExist(err))
	})

	t.Run("returns nil for a missing path (ENOENT is tolerated)", func(t *testing.T) {
		dir := t.TempDir()
		missing := filepath.Join(dir, "nowhere")
		assert.NoError(t, Remove(missing))
	})

	t.Run("removes an empty directory", func(t *testing.T) {
		dir := t.TempDir()
		sub := filepath.Join(dir, "sub")
		require.NoError(t, os.Mkdir(sub, 0o755))

		assert.NoError(t, Remove(sub))
		_, err := os.Stat(sub)
		assert.True(t, os.IsNotExist(err))
	})
}

func TestRemoveAll(t *testing.T) {
	t.Run("removes a non-empty directory tree", func(t *testing.T) {
		dir := t.TempDir()
		sub := filepath.Join(dir, "a", "b")
		require.NoError(t, os.MkdirAll(sub, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(sub, "c.txt"), []byte("c"), 0o644))

		assert.NoError(t, RemoveAll(filepath.Join(dir, "a")))
		_, err := os.Stat(filepath.Join(dir, "a"))
		assert.True(t, os.IsNotExist(err))
	})

	t.Run("returns nil for a missing path (ENOENT is tolerated)", func(t *testing.T) {
		dir := t.TempDir()
		missing := filepath.Join(dir, "nowhere")
		assert.NoError(t, RemoveAll(missing))
	})
}

func TestRename(t *testing.T) {
	t.Run("renames a file", func(t *testing.T) {
		dir := t.TempDir()
		src := filepath.Join(dir, "src.txt")
		dst := filepath.Join(dir, "dst.txt")
		require.NoError(t, os.WriteFile(src, []byte("hi"), 0o644))

		assert.NoError(t, Rename(src, dst))
		_, err := os.Stat(src)
		assert.True(t, os.IsNotExist(err))
		b, err := os.ReadFile(dst)
		assert.NoError(t, err)
		assert.Equal(t, "hi", string(b))
	})

	t.Run("first attempt returns error when source does not exist", func(t *testing.T) {
		dir := t.TempDir()
		err := Rename(filepath.Join(dir, "ghost"), filepath.Join(dir, "dst"))
		assert.Error(t, err)
	})
}
