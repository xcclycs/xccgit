// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRemove covers the success path and the "already gone" contract.
// The internal retry loop cannot be reliably triggered on a single-threaded
// test, but the documented behaviour (success returns nil, missing file is
// treated as already deleted) must be locked down so future refactors of
// the retry loop don't regress these invariants.
func TestRemove(t *testing.T) {
	dir := t.TempDir()

	t.Run("removes an existing file", func(t *testing.T) {
		p := filepath.Join(dir, "exists.txt")
		require.NoError(t, os.WriteFile(p, []byte("x"), 0o600))
		assert.NoError(t, Remove(p))
		assert.False(t, fileExists(t, p))
	})

	t.Run("removing a non-existent file returns nil", func(t *testing.T) {
		// The "it's already gone" branch must not bubble ENOENT back to
		// the caller; this is relied upon by cleanup paths.
		assert.NoError(t, Remove(filepath.Join(dir, "missing.txt")))
	})

	t.Run("removes an empty directory", func(t *testing.T) {
		sub := filepath.Join(dir, "empty-dir")
		require.NoError(t, os.Mkdir(sub, 0o755))
		assert.NoError(t, Remove(sub))
		assert.False(t, fileExists(t, sub))
	})
}

// TestRemoveAll covers the recursive removal path. The retry-on-EBUSY/ENOTEMPTY
// loop is platform-specific; here we lock down the deterministic behaviour.
func TestRemoveAll(t *testing.T) {
	dir := t.TempDir()

	t.Run("removes a non-empty directory tree", func(t *testing.T) {
		root := filepath.Join(dir, "tree")
		require.NoError(t, os.MkdirAll(filepath.Join(root, "a", "b"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, "a", "b", "f.txt"), []byte("hi"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "top.txt"), []byte("top"), 0o600))

		assert.NoError(t, RemoveAll(root))
		assert.False(t, fileExists(t, root))
	})

	t.Run("removing a non-existent path returns nil", func(t *testing.T) {
		assert.NoError(t, RemoveAll(filepath.Join(dir, "never-existed")))
	})
}

// TestRename covers the rename helper. The first-iteration short-circuit
// (when the source does not exist) is a meaningful behaviour: callers use
// Rename to perform best-effort moves and treat "source missing" as a
// hard failure on the first try, not after retrying.
func TestRename(t *testing.T) {
	dir := t.TempDir()

	t.Run("renames an existing file", func(t *testing.T) {
		src := filepath.Join(dir, "src.txt")
		dst := filepath.Join(dir, "dst.txt")
		require.NoError(t, os.WriteFile(src, []byte("payload"), 0o600))

		assert.NoError(t, Rename(src, dst))
		assert.False(t, fileExists(t, src))
		assert.True(t, fileExists(t, dst))
	})

	t.Run("renaming a non-existent source returns an error", func(t *testing.T) {
		// Per the function, on the first iteration a missing source
		// returns the os.IsNotExist error directly.
		err := Rename(filepath.Join(dir, "ghost"), filepath.Join(dir, "target"))
		assert.Error(t, err)
		assert.True(t, os.IsNotExist(err), "expected os.IsNotExist, got %v", err)
	})

	t.Run("renaming over an existing destination succeeds on POSIX", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("os.Rename on Windows fails if destination exists")
		}
		src := filepath.Join(dir, "src2.txt")
		dst := filepath.Join(dir, "dst2.txt")
		require.NoError(t, os.WriteFile(src, []byte("new"), 0o600))
		require.NoError(t, os.WriteFile(dst, []byte("old"), 0o600))

		assert.NoError(t, Rename(src, dst))
		assert.True(t, fileExists(t, dst))
		assert.Equal(t, "new", readFile(t, dst))
	})
}

func fileExists(t *testing.T, p string) bool {
	t.Helper()
	_, err := os.Stat(p)
	return err == nil
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	require.NoError(t, err)
	return string(b)
}
