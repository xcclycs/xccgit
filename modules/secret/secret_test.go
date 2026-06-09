// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package secret

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAesEncryptDecrypt(t *testing.T) {
	testCases := []struct {
		name string
		key  []byte
		text []byte
	}{
		{
			name: "AES encryption with valid 16-byte key",
			key:  []byte("test-key-1234567"),
			text: []byte("Hello, World!"),
		},
		{
			name: "AES encryption with empty text",
			key:  []byte("test-key-1234567"),
			text: []byte(""),
		},
		{
			name: "AES encryption with special characters",
			key:  []byte("test-key-1234567"),
			text: []byte("!@#$%^&*()_+-=[]{}|;:,.<>?"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			encrypted, err := AesEncrypt(tc.key, tc.text)
			assert.NoError(t, err)
			assert.NotEmpty(t, encrypted)

			decrypted, err := AesDecrypt(tc.key, encrypted)
			assert.NoError(t, err)
			assert.Equal(t, string(tc.text), string(decrypted))
		})
	}
}

func TestAesEncryptInvalidKey(t *testing.T) {
	_, err := AesEncrypt([]byte("short"), []byte("test"))
	assert.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "invalid key"))
}

func TestAesDecryptInvalidInput(t *testing.T) {
	key := []byte("test-key-1234567")

	testCases := []struct {
		name    string
		text    []byte
		wantErr bool
	}{
		{
			name:    "Ciphertext too short",
			text:    []byte("short"),
			wantErr: true,
		},
		{
			name:    "Nil ciphertext",
			text:    nil,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := AesDecrypt(key, tc.text)
			assert.Error(t, err)
		})
	}
}

func TestEncryptDecryptSecret(t *testing.T) {
	testCases := []struct {
		name string
		key  string
		str  string
	}{
		{
			name: "Encrypt and decrypt simple string",
			key:  "my-secret-key",
			str:  "Hello, World!",
		},
		{
			name: "Encrypt and decrypt empty string",
			key:  "my-secret-key",
			str:  "",
		},
		{
			name: "Encrypt and decrypt special characters",
			key:  "my-secret-key",
			str:  "!@#$%^&*()_+-=[]{}|;:,.<>?",
		},
		{
			name: "Encrypt and decrypt long string",
			key:  "my-secret-key",
			str:  "This is a very long string that should be encrypted and decrypted correctly without any issues",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			encrypted, err := EncryptSecret(tc.key, tc.str)
			assert.NoError(t, err)
			assert.NotEmpty(t, encrypted)

			decrypted, err := DecryptSecret(tc.key, encrypted)
			assert.NoError(t, err)
			assert.Equal(t, tc.str, decrypted)
		})
	}
}

func TestEncryptDecryptSecretWithDifferentKey(t *testing.T) {
	key1 := "my-secret-key"
	key2 := "different-key"
	str := "Hello, World!"

	encrypted, err := EncryptSecret(key1, str)
	assert.NoError(t, err)

	_, err = DecryptSecret(key2, encrypted)
	assert.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "key (maybe SECRET_KEY?) might be incorrect"))
}

func TestDecryptSecretInvalidHex(t *testing.T) {
	key := "my-secret-key"
	invalidHex := "invalid-hex-string!!"

	_, err := DecryptSecret(key, invalidHex)
	assert.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "invalid hex string"))
}