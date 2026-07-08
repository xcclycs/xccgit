// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hash

import (
	"errors"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseIntParam(t *testing.T) {
	tests := []struct {
		name          string
		value         string
		param         string
		algorithmName string
		config        string
		previousErr   error
		expected      int
		expectErr     bool
	}{
		{
			name:          "valid integer",
			value:         "10",
			param:         "cost",
			algorithmName: "bcrypt",
			config:        "10",
			previousErr:   nil,
			expected:      10,
			expectErr:     false,
		},
		{
			name:          "valid zero",
			value:         "0",
			param:         "iter",
			algorithmName: "pbkdf2",
			config:        "0$50",
			previousErr:   nil,
			expected:      0,
			expectErr:     false,
		},
		{
			name:          "valid large number",
			value:         "65536",
			param:         "memory",
			algorithmName: "argon2",
			config:        "2$65536$8$50",
			previousErr:   nil,
			expected:      65536,
			expectErr:     false,
		},
		{
			name:          "invalid non-numeric",
			value:         "abc",
			param:         "cost",
			algorithmName: "bcrypt",
			config:        "abc",
			previousErr:   nil,
			expected:      0,
			expectErr:     true,
		},
		{
			name:          "invalid empty string",
			value:         "",
			param:         "iter",
			algorithmName: "pbkdf2",
			config:        "$50",
			previousErr:   nil,
			expected:      0,
			expectErr:     true,
		},
		{
			name:          "invalid float",
			value:         "10.5",
			param:         "cost",
			algorithmName: "bcrypt",
			config:        "10.5",
			previousErr:   nil,
			expected:      0,
			expectErr:     true,
		},
		{
			name:          "preserves previous error",
			value:         "10",
			param:         "cost",
			algorithmName: "bcrypt",
			config:        "10",
			previousErr:   errors.New("previous error"),
			expected:      10,
			expectErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseIntParam(tt.value, tt.param, tt.algorithmName, tt.config, tt.previousErr)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParseUintParamUint32(t *testing.T) {
	tests := []struct {
		name          string
		value         string
		param         string
		algorithmName string
		config        string
		previousErr   error
		expected      uint32
		expectErr     bool
	}{
		{
			name:          "valid uint32",
			value:         "65536",
			param:         "memory",
			algorithmName: "argon2",
			config:        "2$65536$8$50",
			previousErr:   nil,
			expected:      65536,
			expectErr:     false,
		},
		{
			name:          "valid small uint32",
			value:         "8",
			param:         "threads",
			algorithmName: "argon2",
			config:        "2$65536$8$50",
			previousErr:   nil,
			expected:      8,
			expectErr:     false,
		},
		{
			name:          "valid zero",
			value:         "0",
			param:         "keyLen",
			algorithmName: "pbkdf2",
			config:        "10000$0",
			previousErr:   nil,
			expected:      0,
			expectErr:     false,
		},
		{
			name:          "invalid non-numeric",
			value:         "xyz",
			param:         "threads",
			algorithmName: "argon2",
			config:        "2$65536$xyz$50",
			previousErr:   nil,
			expected:      0,
			expectErr:     true,
		},
		{
			name:          "invalid negative",
			value:         "-1",
			param:         "memory",
			algorithmName: "argon2",
			config:        "2$-1$8$50",
			previousErr:   nil,
			expected:      0,
			expectErr:     true,
		},
		{
			name:          "valid 256 for uint32",
			value:         "256",
			param:         "memory",
			algorithmName: "argon2",
			config:        "2$256$8$50",
			previousErr:   nil,
			expected:      256,
			expectErr:     false,
		},
		{
			name:          "preserves previous error",
			value:         "65536",
			param:         "memory",
			algorithmName: "argon2",
			config:        "2$65536$8$50",
			previousErr:   errors.New("previous error"),
			expected:      65536,
			expectErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseUintParam[uint32](tt.value, tt.param, tt.algorithmName, tt.config, tt.previousErr)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expected, result)
		})
	}

	t.Run("uint32 max value", func(t *testing.T) {
		maxStr := strconv.FormatUint(uint64(^uint32(0)), 10)
		result, err := parseUintParam[uint32](maxStr, "memory", "argon2", "2$"+maxStr+"$8$50", nil)
		assert.NoError(t, err)
		assert.Equal(t, uint32(^uint32(0)), result)
	})
}

func TestParseUintParamUint8(t *testing.T) {
	tests := []struct {
		name          string
		value         string
		param         string
		algorithmName string
		config        string
		previousErr   error
		expected      uint8
		expectErr     bool
	}{
		{
			name:          "valid uint8",
			value:         "8",
			param:         "threads",
			algorithmName: "argon2",
			config:        "2$65536$8$50",
			previousErr:   nil,
			expected:      8,
			expectErr:     false,
		},
		{
			name:          "valid zero",
			value:         "0",
			param:         "threads",
			algorithmName: "argon2",
			config:        "2$65536$0$50",
			previousErr:   nil,
			expected:      0,
			expectErr:     false,
		},
		{
			name:          "invalid non-numeric",
			value:         "xyz",
			param:         "threads",
			algorithmName: "argon2",
			config:        "2$65536$xyz$50",
			previousErr:   nil,
			expected:      0,
			expectErr:     true,
		},
		{
			name:          "invalid negative",
			value:         "-1",
			param:         "threads",
			algorithmName: "argon2",
			config:        "2$65536$-1$50",
			previousErr:   nil,
			expected:      0,
			expectErr:     true,
		},
		{
			name:          "uint8 overflow",
			value:         "256",
			param:         "threads",
			algorithmName: "argon2",
			config:        "2$65536$256$50",
			previousErr:   nil,
			expected:      0,
			expectErr:     true,
		},
		{
			name:          "large value overflow uint8",
			value:         "65536",
			param:         "threads",
			algorithmName: "argon2",
			config:        "2$65536$65536$50",
			previousErr:   nil,
			expected:      0,
			expectErr:     true,
		},
		{
			name:          "preserves previous error",
			value:         "8",
			param:         "threads",
			algorithmName: "argon2",
			config:        "2$65536$8$50",
			previousErr:   errors.New("previous error"),
			expected:      8,
			expectErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseUintParam[uint8](tt.value, tt.param, tt.algorithmName, tt.config, tt.previousErr)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expected, result)
		})
	}

	t.Run("uint8 max value", func(t *testing.T) {
		result, err := parseUintParam[uint8]("255", "threads", "argon2", "2$65536$255$50", nil)
		assert.NoError(t, err)
		assert.Equal(t, uint8(255), result)
	})
}