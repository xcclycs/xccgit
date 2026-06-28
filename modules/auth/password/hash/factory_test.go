// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hash

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewArgon2Hasher(t *testing.T) {
	t.Run("default config", func(t *testing.T) {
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
		hasher := NewArgon2Hasher("2$65536$8")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric time", func(t *testing.T) {
		hasher := NewArgon2Hasher("abc$65536$8$50")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric memory", func(t *testing.T) {
		hasher := NewArgon2Hasher("2$invalid$8$50")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric threads", func(t *testing.T) {
		hasher := NewArgon2Hasher("2$65536$abc$50")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric keyLen", func(t *testing.T) {
		hasher := NewArgon2Hasher("2$65536$8$abc")
		assert.Nil(t, hasher)
	})

	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *Argon2Hasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})
}

func TestNewBcryptHasher(t *testing.T) {
	t.Run("default config", func(t *testing.T) {
		hasher := NewBcryptHasher("")
		assert.NotNil(t, hasher)
		assert.Equal(t, 10, hasher.cost)
	})

	t.Run("valid config", func(t *testing.T) {
		hasher := NewBcryptHasher("12")
		assert.NotNil(t, hasher)
		assert.Equal(t, 12, hasher.cost)
	})

	t.Run("invalid config - non-numeric", func(t *testing.T) {
		hasher := NewBcryptHasher("abc")
		assert.Nil(t, hasher)
	})

	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *BcryptHasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})

	t.Run("nil hasher VerifyPassword", func(t *testing.T) {
		var hasher *BcryptHasher
		result := hasher.VerifyPassword("password", "hash", "salt")
		assert.False(t, result)
	})
}

func TestNewPBKDF2Hasher(t *testing.T) {
	t.Run("default config", func(t *testing.T) {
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

	t.Run("invalid config - non-numeric iter", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("abc$50")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric keyLen", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("10000$abc")
		assert.Nil(t, hasher)
	})

	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *PBKDF2Hasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})
}

func TestNewScryptHasher(t *testing.T) {
	t.Run("default config", func(t *testing.T) {
		hasher := NewScryptHasher("")
		assert.NotNil(t, hasher)
		assert.Equal(t, 1<<16, hasher.n)
		assert.Equal(t, 16, hasher.r)
		assert.Equal(t, 2, hasher.p)
		assert.Equal(t, 50, hasher.keyLen)
	})

	t.Run("valid config", func(t *testing.T) {
		hasher := NewScryptHasher("32768$8$4$64")
		assert.NotNil(t, hasher)
		assert.Equal(t, 32768, hasher.n)
		assert.Equal(t, 8, hasher.r)
		assert.Equal(t, 4, hasher.p)
		assert.Equal(t, 64, hasher.keyLen)
	})

	t.Run("invalid config - wrong number of parts", func(t *testing.T) {
		hasher := NewScryptHasher("65536$16$2")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric n", func(t *testing.T) {
		hasher := NewScryptHasher("abc$16$2$50")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric r", func(t *testing.T) {
		hasher := NewScryptHasher("65536$abc$2$50")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric p", func(t *testing.T) {
		hasher := NewScryptHasher("65536$16$abc$50")
		assert.Nil(t, hasher)
	})

	t.Run("invalid config - non-numeric keyLen", func(t *testing.T) {
		hasher := NewScryptHasher("65536$16$2$abc")
		assert.Nil(t, hasher)
	})

	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *ScryptHasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})
}

func TestParseUintParam(t *testing.T) {
	t.Run("valid uint32", func(t *testing.T) {
		val, err := parseUintParam[uint32]("65536", "memory", "argon2", "2$65536$8$50", nil)
		assert.NoError(t, err)
		assert.Equal(t, uint32(65536), val)
	})

	t.Run("valid uint8", func(t *testing.T) {
		val, err := parseUintParam[uint8]("8", "threads", "argon2", "2$65536$8$50", nil)
		assert.NoError(t, err)
		assert.Equal(t, uint8(8), val)
	})

	t.Run("invalid uint32", func(t *testing.T) {
		val, err := parseUintParam[uint32]("abc", "memory", "argon2", "2$abc$8$50", nil)
		assert.Error(t, err)
		assert.Equal(t, uint32(0), val)
	})

	t.Run("invalid uint8", func(t *testing.T) {
		val, err := parseUintParam[uint8]("xyz", "threads", "argon2", "2$65536$xyz$50", nil)
		assert.Error(t, err)
		assert.Equal(t, uint8(0), val)
	})

	t.Run("propagates previous error", func(t *testing.T) {
		prevErr := assert.AnError
		val, err := parseUintParam[uint32]("65536", "memory", "argon2", "2$65536$8$50", prevErr)
		assert.ErrorIs(t, err, prevErr)
		assert.Equal(t, uint32(65536), val)
	})
}

func TestParseIntParam(t *testing.T) {
	t.Run("valid int", func(t *testing.T) {
		val, err := parseIntParam("10000", "iter", "pbkdf2", "10000$50", nil)
		assert.NoError(t, err)
		assert.Equal(t, 10000, val)
	})

	t.Run("invalid int", func(t *testing.T) {
		val, err := parseIntParam("abc", "iter", "pbkdf2", "abc$50", nil)
		assert.Error(t, err)
		assert.Equal(t, 0, val)
	})

	t.Run("propagates previous error", func(t *testing.T) {
		prevErr := assert.AnError
		val, err := parseIntParam("10000", "iter", "pbkdf2", "10000$50", prevErr)
		assert.ErrorIs(t, err, prevErr)
		assert.Equal(t, 10000, val)
	})
}