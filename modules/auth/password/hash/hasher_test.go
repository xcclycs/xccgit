// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hash

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArgon2Hasher(t *testing.T) {
	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *Argon2Hasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})

	t.Run("empty config", func(t *testing.T) {
		hasher := NewArgon2Hasher("")
		assert.NotNil(t, hasher)
		assert.Equal(t, uint32(2), hasher.time)
		assert.Equal(t, uint32(1<<16), hasher.memory)
		assert.Equal(t, uint8(8), hasher.threads)
		assert.Equal(t, uint32(50), hasher.keyLen)
	})

	t.Run("valid config", func(t *testing.T) {
		hasher := NewArgon2Hasher("3$131072$4$64")
		assert.NotNil(t, hasher)
		assert.Equal(t, uint32(3), hasher.time)
		assert.Equal(t, uint32(131072), hasher.memory)
		assert.Equal(t, uint8(4), hasher.threads)
		assert.Equal(t, uint32(64), hasher.keyLen)
	})

	t.Run("invalid config - wrong number of parts", func(t *testing.T) {
		hasher := NewArgon2Hasher("1$2")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric", func(t *testing.T) {
		hasher := NewArgon2Hasher("abc$def$ghi$jkl")
		assert.Nil(t, hasher)
	})

	t.Run("hash produces output", func(t *testing.T) {
		hasher := NewArgon2Hasher("")
		result := hasher.HashWithSaltBytes("testpassword", []byte("testsalt"))
		assert.NotEmpty(t, result)
	})
}

func TestBcryptHasher(t *testing.T) {
	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *BcryptHasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})

	t.Run("empty config", func(t *testing.T) {
		hasher := NewBcryptHasher("")
		assert.NotNil(t, hasher)
		assert.Equal(t, 10, hasher.cost)
	})

	t.Run("valid config", func(t *testing.T) {
		hasher := NewBcryptHasher("12")
		assert.NotNil(t, hasher)
		assert.Equal(t, 12, hasher.cost)
	})

	t.Run("invalid config", func(t *testing.T) {
		hasher := NewBcryptHasher("invalid")
		assert.Nil(t, hasher)
	})

	t.Run("hash produces output", func(t *testing.T) {
		hasher := NewBcryptHasher("")
		result := hasher.HashWithSaltBytes("testpassword", []byte("testsalt"))
		assert.NotEmpty(t, result)
		assert.Contains(t, result, "$2a$")
	})

	t.Run("VerifyPassword", func(t *testing.T) {
		hasher := NewBcryptHasher("")
		hash := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.True(t, hasher.VerifyPassword("password", hash, "salt"))
		assert.False(t, hasher.VerifyPassword("wrongpassword", hash, "salt"))
	})
}

func TestPBKDF2Hasher(t *testing.T) {
	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *PBKDF2Hasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})

	t.Run("empty config", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("")
		assert.NotNil(t, hasher)
		assert.Equal(t, 10_000, hasher.iter)
		assert.Equal(t, 50, hasher.keyLen)
	})

	t.Run("valid config", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("20000$64")
		assert.NotNil(t, hasher)
		assert.Equal(t, 20000, hasher.iter)
		assert.Equal(t, 64, hasher.keyLen)
	})

	t.Run("invalid config - wrong number of parts", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("10000")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("abc$def")
		assert.Nil(t, hasher)
	})

	t.Run("hash produces output", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("")
		result := hasher.HashWithSaltBytes("testpassword", []byte("testsalt"))
		assert.NotEmpty(t, result)
	})
}

func TestScryptHasher(t *testing.T) {
	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *ScryptHasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})

	t.Run("empty config", func(t *testing.T) {
		hasher := NewScryptHasher("")
		assert.NotNil(t, hasher)
		assert.Equal(t, 1<<16, hasher.n)
		assert.Equal(t, 16, hasher.r)
		assert.Equal(t, 2, hasher.p)
		assert.Equal(t, 50, hasher.keyLen)
	})

	t.Run("valid config", func(t *testing.T) {
		hasher := NewScryptHasher("32768$8$1$64")
		assert.NotNil(t, hasher)
		assert.Equal(t, 32768, hasher.n)
		assert.Equal(t, 8, hasher.r)
		assert.Equal(t, 1, hasher.p)
		assert.Equal(t, 64, hasher.keyLen)
	})

	t.Run("invalid config - wrong number of parts", func(t *testing.T) {
		hasher := NewScryptHasher("1$2$3")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric", func(t *testing.T) {
		hasher := NewScryptHasher("a$b$c$d")
		assert.Nil(t, hasher)
	})

	t.Run("hash produces output", func(t *testing.T) {
		hasher := NewScryptHasher("")
		result := hasher.HashWithSaltBytes("testpassword", []byte("testsalt"))
		assert.NotEmpty(t, result)
	})
}