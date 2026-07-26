// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package lfs

import (
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringContent(t *testing.T) {
	p := Pointer{Oid: "4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393", Size: 1234}
	expected := "version https://git-lfs.github.com/spec/v1\noid sha256:4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393\nsize 1234\n"
	assert.Equal(t, expected, p.StringContent())
}

func TestRelativePath(t *testing.T) {
	p := Pointer{Oid: "4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393"}
	expected := path.Join("4d", "7a", "214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393")
	assert.Equal(t, expected, p.RelativePath())

	p2 := Pointer{Oid: "4d7a"}
	assert.Equal(t, "4d7a", p2.RelativePath())
}

func TestIsValid(t *testing.T) {
	p := Pointer{}
	assert.False(t, p.IsValid())

	p = Pointer{Oid: "123"}
	assert.False(t, p.IsValid())

	p = Pointer{Oid: "z4cb57646c54a297c9807697e80a30946f79a4b82cb079d2606847825b1812cc"}
	assert.False(t, p.IsValid())

	p = Pointer{Oid: "94cb57646c54a297c9807697e80a30946f79a4b82cb079d2606847825b1812cc"}
	assert.True(t, p.IsValid())

	p = Pointer{Oid: "94cb57646c54a297c9807697e80a30946f79a4b82cb079d2606847825b1812cc", Size: -1}
	assert.False(t, p.IsValid())
}

func TestGeneratePointer(t *testing.T) {
	p, err := GeneratePointer(strings.NewReader("Gitea"))
	assert.NoError(t, err)
	assert.True(t, p.IsValid())
	assert.Equal(t, "94cb57646c54a297c9807697e80a30946f79a4b82cb079d2606847825b1812cc", p.Oid)
	assert.Equal(t, int64(5), p.Size)
}

func TestReadPointerFromBuffer(t *testing.T) {
	p, err := ReadPointerFromBuffer([]byte{})
	assert.ErrorIs(t, err, ErrMissingPrefix)
	assert.False(t, p.IsValid())

	p, err = ReadPointerFromBuffer([]byte("test"))
	assert.ErrorIs(t, err, ErrMissingPrefix)
	assert.False(t, p.IsValid())

	p, err = ReadPointerFromBuffer([]byte("version https://git-lfs.github.com/spec/v1\n"))
	assert.ErrorIs(t, err, ErrInvalidStructure)
	assert.False(t, p.IsValid())

	p, err = ReadPointerFromBuffer([]byte("version https://git-lfs.github.com/spec/v1\noid sha256:4d7a\nsize 1234\n"))
	assert.ErrorIs(t, err, ErrInvalidOIDFormat)
	assert.False(t, p.IsValid())

	p, err = ReadPointerFromBuffer([]byte("version https://git-lfs.github.com/spec/v1\noid sha256:4d7a2146z4ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393\nsize 1234\n"))
	assert.ErrorIs(t, err, ErrInvalidOIDFormat)
	assert.False(t, p.IsValid())

	p, err = ReadPointerFromBuffer([]byte("version https://git-lfs.github.com/spec/v1\noid sha256:4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393\ntest 1234\n"))
	assert.Error(t, err)
	assert.False(t, p.IsValid())

	p, err = ReadPointerFromBuffer([]byte("version https://git-lfs.github.com/spec/v1\noid sha256:4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393\nsize test\n"))
	assert.Error(t, err)
	assert.False(t, p.IsValid())

	p, err = ReadPointerFromBuffer([]byte("version https://git-lfs.github.com/spec/v1\noid sha256:4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393\nsize 1234\n"))
	assert.NoError(t, err)
	assert.True(t, p.IsValid())
	assert.Equal(t, "4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393", p.Oid)
	assert.Equal(t, int64(1234), p.Size)

	p, err = ReadPointerFromBuffer([]byte("version https://git-lfs.github.com/spec/v1\noid sha256:4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393\nsize 1234\ntest"))
	assert.NoError(t, err)
	assert.True(t, p.IsValid())
	assert.Equal(t, "4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393", p.Oid)
	assert.Equal(t, int64(1234), p.Size)
}

func TestReadPointer(t *testing.T) {
	p, err := ReadPointer(strings.NewReader("version https://git-lfs.github.com/spec/v1\noid sha256:4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393\nsize 1234\n"))
	assert.NoError(t, err)
	assert.True(t, p.IsValid())
	assert.Equal(t, "4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393", p.Oid)
	assert.Equal(t, int64(1234), p.Size)
}

func TestPointer_LogString(t *testing.T) {
	t.Run("empty pointer uses the empty marker", func(t *testing.T) {
		// An uninitialized Pointer must produce the "<LFSPointer empty>" marker
		// so log lines are not filled with "::0" noise.
		p := Pointer{}
		assert.Equal(t, "<LFSPointer empty>", p.LogString())
	})

	t.Run("oid only with non-zero size still uses the formatted branch", func(t *testing.T) {
		// Only when BOTH Oid and Size are zero do we hit the empty branch;
		// setting only one of them must take the formatted branch.
		p := Pointer{Size: 0, Oid: "4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393"}
		assert.Equal(t, "<LFSPointer 4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393:0>", p.LogString())
	})

	t.Run("populated pointer formats oid and size", func(t *testing.T) {
		p := Pointer{Oid: "4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393", Size: 1234}
		assert.Equal(t, "<LFSPointer 4d7a214614ab2935c943f9e0ff69d22eadbb8f32b1258daaa5e2ca24d17e2393:1234>", p.LogString())
	})
}

func TestPointer_IsValid_EdgeCases(t *testing.T) {
	t.Run("empty Oid rejected", func(t *testing.T) {
		// Zero-value Pointer has empty Oid and zero size; must be invalid.
		assert.False(t, (Pointer{}).IsValid())
	})

	t.Run("Oid exactly 64 chars but not hex rejected", func(t *testing.T) {
		// Length matches but characters include a non-hex 'g' at the end.
		bad := strings.Repeat("a", 63) + "g"
		assert.Len(t, bad, 64)
		assert.False(t, (Pointer{Oid: bad, Size: 1}).IsValid())
	})

	t.Run("Oid 65 chars rejected", func(t *testing.T) {
		// Anything longer than 64 chars is rejected by the length check,
		// even when it's a valid hex string.
		assert.False(t, (Pointer{Oid: strings.Repeat("a", 65), Size: 1}).IsValid())
	})

	t.Run("uppercase hex Oid rejected", func(t *testing.T) {
		// The regex only accepts lowercase a-f; uppercase SHA OIDs must be
		// flagged invalid so the caller does not pass them to storage.
		upper := "94CB57646C54A297C9807697E80A30946F79A4B82CB079D2606847825B1812CC"
		assert.Len(t, upper, 64)
		assert.False(t, (Pointer{Oid: upper, Size: 1}).IsValid())
	})

	t.Run("zero size is allowed", func(t *testing.T) {
		// Size 0 is valid (an empty LFS object is a real edge case).
		assert.True(t, (Pointer{Oid: "94cb57646c54a297c9807697e80a30946f79a4b82cb079d2606847825b1812cc", Size: 0}).IsValid())
	})
}
