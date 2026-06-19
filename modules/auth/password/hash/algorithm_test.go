// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hash

import (
	"strings"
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

	t.Run("custom config", func(t *testing.T) {
		hasher := NewArgon2Hasher("3$131072$4$64")
		assert.NotNil(t, hasher)
		assert.Equal(t, uint32(3), hasher.time)
		assert.Equal(t, uint32(131072), hasher.memory)
		assert.Equal(t, uint8(4), hasher.threads)
		assert.Equal(t, uint32(64), hasher.keyLen)
	})

	t.Run("invalid config format", func(t *testing.T) {
		hasher := NewArgon2Hasher("invalid")
		assert.Nil(t, hasher)
	})

	t.Run("invalid uint params", func(t *testing.T) {
		hasher := NewArgon2Hasher("abc$131072$4$64")
		assert.Nil(t, hasher)

		hasher = NewArgon2Hasher("3$abc$4$64")
		assert.Nil(t, hasher)

		hasher = NewArgon2Hasher("3$131072$abc$64")
		assert.Nil(t, hasher)

		hasher = NewArgon2Hasher("3$131072$4$abc")
		assert.Nil(t, hasher)
	})

	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *Argon2Hasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})

	t.Run("hash produces output", func(t *testing.T) {
		hasher := NewArgon2Hasher("")
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.NotEmpty(t, result)
		assert.Len(t, result, 100)
	})
}

func TestNewBcryptHasher(t *testing.T) {
	t.Run("default config", func(t *testing.T) {
		hasher := NewBcryptHasher("")
		assert.NotNil(t, hasher)
		assert.Equal(t, 10, hasher.cost)
	})

	t.Run("custom config", func(t *testing.T) {
		hasher := NewBcryptHasher("12")
		assert.NotNil(t, hasher)
		assert.Equal(t, 12, hasher.cost)
	})

	t.Run("invalid config", func(t *testing.T) {
		hasher := NewBcryptHasher("invalid")
		assert.Nil(t, hasher)
	})

	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *BcryptHasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})

	t.Run("hash produces output", func(t *testing.T) {
		hasher := NewBcryptHasher("")
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.NotEmpty(t, result)
		assert.True(t, strings.HasPrefix(result, "$2a$"))
	})

	t.Run("verify password", func(t *testing.T) {
		hasher := NewBcryptHasher("")
		hash := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.True(t, hasher.VerifyPassword("password", hash, ""))
		assert.False(t, hasher.VerifyPassword("wrong", hash, ""))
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

	t.Run("custom config", func(t *testing.T) {
		hasher := NewScryptHasher("32768$8$1$32")
		assert.NotNil(t, hasher)
		assert.Equal(t, 32768, hasher.n)
		assert.Equal(t, 8, hasher.r)
		assert.Equal(t, 1, hasher.p)
		assert.Equal(t, 32, hasher.keyLen)
	})

	t.Run("invalid config format", func(t *testing.T) {
		hasher := NewScryptHasher("invalid")
		assert.Nil(t, hasher)
	})

	t.Run("invalid int params", func(t *testing.T) {
		hasher := NewScryptHasher("abc$8$1$32")
		assert.Nil(t, hasher)

		hasher = NewScryptHasher("32768$abc$1$32")
		assert.Nil(t, hasher)

		hasher = NewScryptHasher("32768$8$abc$32")
		assert.Nil(t, hasher)

		hasher = NewScryptHasher("32768$8$1$abc")
		assert.Nil(t, hasher)
	})

	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *ScryptHasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})

	t.Run("hash produces output", func(t *testing.T) {
		hasher := NewScryptHasher("")
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.NotEmpty(t, result)
		assert.Len(t, result, 100)
	})
}

func TestNewPBKDF2Hasher(t *testing.T) {
	t.Run("default config", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("")
		assert.NotNil(t, hasher)
		assert.Equal(t, 10000, hasher.iter)
		assert.Equal(t, 50, hasher.keyLen)
	})

	t.Run("custom config", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("320000$64")
		assert.NotNil(t, hasher)
		assert.Equal(t, 320000, hasher.iter)
		assert.Equal(t, 64, hasher.keyLen)
	})

	t.Run("invalid config format", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("invalid")
		assert.Nil(t, hasher)
	})

	t.Run("invalid int params", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("abc$64")
		assert.Nil(t, hasher)

		hasher = NewPBKDF2Hasher("320000$abc")
		assert.Nil(t, hasher)
	})

	t.Run("nil hasher HashWithSaltBytes", func(t *testing.T) {
		var hasher *PBKDF2Hasher
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.Empty(t, result)
	})

	t.Run("hash produces output", func(t *testing.T) {
		hasher := NewPBKDF2Hasher("")
		result := hasher.HashWithSaltBytes("password", []byte("salt"))
		assert.NotEmpty(t, result)
		assert.Len(t, result, 100)
	})
}

func TestParseParams(t *testing.T) {
	t.Run("parseIntParam success", func(t *testing.T) {
		result, err := parseIntParam("123", "param", "algo", "config", nil)
		assert.NoError(t, err)
		assert.Equal(t, 123, result)
	})

	t.Run("parseIntParam error", func(t *testing.T) {
		result, err := parseIntParam("abc", "param", "algo", "config", nil)
		assert.Error(t, err)
		assert.Equal(t, 0, result)
	})

	t.Run("parseIntParam previous error preserved", func(t *testing.T) {
		prevErr := &parseError{}
		result, err := parseIntParam("123", "param", "algo", "config", prevErr)
		assert.ErrorIs(t, err, prevErr)
		assert.Equal(t, 123, result)
	})

	t.Run("parseUintParam uint32 success", func(t *testing.T) {
		result, err := parseUintParam[uint32]("123", "param", "algo", "config", nil)
		assert.NoError(t, err)
		assert.Equal(t, uint32(123), result)
	})

	t.Run("parseUintParam uint8 success", func(t *testing.T) {
		result, err := parseUintParam[uint8]("42", "param", "algo", "config", nil)
		assert.NoError(t, err)
		assert.Equal(t, uint8(42), result)
	})

	t.Run("parseUintParam error", func(t *testing.T) {
		result, err := parseUintParam[uint32]("abc", "param", "algo", "config", nil)
		assert.Error(t, err)
		assert.Equal(t, uint32(0), result)
	})

	t.Run("parseUintParam previous error preserved", func(t *testing.T) {
		prevErr := &parseError{}
		result, err := parseUintParam[uint32]("123", "param", "algo", "config", prevErr)
		assert.ErrorIs(t, err, prevErr)
		assert.Equal(t, uint32(123), result)
	})
}

type parseError struct{}

func (e *parseError) Error() string { return "parse error" }