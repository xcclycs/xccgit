// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToInt64(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		want    int64
		wantErr bool
	}{
		{"int zero", int(0), 0, false},
		{"int positive", int(42), 42, false},
		{"int negative", int(-7), -7, false},
		{"int8", int8(8), 8, false},
		{"int16", int16(16), 16, false},
		{"int32", int32(32), 32, false},
		{"int64", int64(64), 64, false},
		{"uint", uint(100), 100, false},
		{"uint8", uint8(8), 8, false},
		{"uint16", uint16(16), 16, false},
		{"uint32", uint32(32), 32, false},
		{"uint64", uint64(64), 64, false},
		{"float32 truncates", float32(3.7), 3, false},
		{"float64 exact", float64(100.0), 100, false},
		{"float64 truncates", float64(-5.9), -5, false},
		{"string valid", "123", 123, false},
		{"string negative", "-1", -1, false},
		{"string invalid", "abc", 0, true},
		{"bool unsupported", true, 0, true},
		{"nil unsupported", nil, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ToInt64(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestToFloat64(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		want    float64
		wantErr bool
	}{
		{"int zero", int(0), 0.0, false},
		{"int positive", int(42), 42.0, false},
		{"int negative", int(-7), -7.0, false},
		{"int8", int8(8), 8.0, false},
		{"int16", int16(16), 16.0, false},
		{"int32", int32(32), 32.0, false},
		{"int64", int64(64), 64.0, false},
		{"uint", uint(100), 100.0, false},
		{"uint8", uint8(8), 8.0, false},
		{"uint16", uint16(16), 16.0, false},
		{"uint32", uint32(32), 32.0, false},
		{"uint64", uint64(64), 64.0, false},
		{"float32", float32(3.5), 3.5, false},
		{"float64", float64(3.14), 3.14, false},
		{"string integer", "42", 42.0, false},
		{"string decimal", "3.14", 3.14, false},
		{"string negative", "-2.5", -2.5, false},
		{"string invalid", "abc", 0, true},
		{"bool unsupported", true, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ToFloat64(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.InDelta(t, tt.want, got, 0.0001)
			}
		})
	}
}

func TestIif(t *testing.T) {
	assert.Equal(t, "yes", Iif(true, "yes", "no"))
	assert.Equal(t, "no", Iif(false, "yes", "no"))
	assert.Equal(t, 1, Iif(42 > 0, 1, 0))
	assert.Equal(t, 0, Iif(42 < 0, 1, 0))
	assert.Equal(t, 3.14, Iif(true, 3.14, 0.0))

	// Verify both branches can be of same type
	var nilSlice []int
	nonNil := []int{1, 2}
	assert.Equal(t, nonNil, Iif(true, nonNil, nilSlice))
}

func TestIfZero(t *testing.T) {
	assert.Equal(t, 42, IfZero(0, 42))
	assert.Equal(t, 7, IfZero(7, 42))

	assert.Equal(t, "default", IfZero("", "default"))
	assert.Equal(t, "value", IfZero("value", "default"))

	var zero [3]int
	nonZero := [3]int{1, 0, 0}
	assert.Equal(t, nonZero, IfZero(zero, nonZero))

	assert.True(t, IfZero(false, true))
	assert.True(t, IfZero(true, false))
}

func TestIfEmpty(t *testing.T) {
	nonNil := []int{1, 2, 3}
	var nilSlice []int

	assert.Equal(t, nonNil, IfEmpty(nilSlice, nonNil))
	assert.Equal(t, nonNil, IfEmpty([]int{}, nonNil))

	result := IfEmpty(nonNil, []int{9, 9})
	assert.Equal(t, []int{1, 2, 3}, result)

	// Empty but non-nil slice should also trigger the default
	empty := []int{}
	result = IfEmpty(empty, nonNil)
	assert.Equal(t, nonNil, result)
}

type testEnum int

func (e testEnum) EnumValues() []testEnum {
	return []testEnum{testEnumOne, testEnumTwo, testEnumThree}
}

const (
	testEnumOne testEnum = iota
	testEnumTwo
	testEnumThree
)

func TestEnumValue(t *testing.T) {
	t.Run("valid value", func(t *testing.T) {
		val, ok := EnumValue(testEnumTwo)
		assert.True(t, ok)
		assert.Equal(t, testEnumTwo, val)
	})

	t.Run("invalid value returns first enum", func(t *testing.T) {
		val, ok := EnumValue(testEnum(99))
		assert.False(t, ok)
		assert.Equal(t, testEnumOne, val)
	})

	t.Run("first value is valid", func(t *testing.T) {
		val, ok := EnumValue(testEnumOne)
		assert.True(t, ok)
		assert.Equal(t, testEnumOne, val)
	})
}

func TestFastCryptoRandomBytes(t *testing.T) {
	t.Run("length zero", func(t *testing.T) {
		result := FastCryptoRandomBytes(0)
		assert.Equal(t, 0, len(result))
	})

	t.Run("deterministic length", func(t *testing.T) {
		for _, n := range []int{1, 4, 16, 32, 64, 256} {
			b := FastCryptoRandomBytes(n)
			assert.Equal(t, n, len(b))
		}
	})

	t.Run("produces different values across calls", func(t *testing.T) {
		b1 := FastCryptoRandomBytes(32)
		b2 := FastCryptoRandomBytes(32)
		assert.NotEqual(t, b1, b2)
	})
}

func TestFastCryptoRandomHex(t *testing.T) {
	t.Run("odd length rounds down", func(t *testing.T) {
		// length/2 bytes => hex string of length
		h := FastCryptoRandomHex(7)
		assert.Equal(t, 6, len(h))
		assert.Regexp(t, regexp.MustCompile(`^[0-9a-f]+$`), h)
	})

	t.Run("even length exact", func(t *testing.T) {
		h := FastCryptoRandomHex(16)
		assert.Equal(t, 16, len(h))
		assert.Regexp(t, regexp.MustCompile(`^[0-9a-f]+$`), h)
	})

	t.Run("deterministic output length", func(t *testing.T) {
		for _, n := range []int{0, 2, 8, 32} {
			h := FastCryptoRandomHex(n)
			assert.Equal(t, n, len(h))
		}
	})

	t.Run("produces different values", func(t *testing.T) {
		h1 := FastCryptoRandomHex(32)
		h2 := FastCryptoRandomHex(32)
		assert.NotEqual(t, h1, h2)
	})
}

func TestToTitleCaseNoLower(t *testing.T) {
	assert.Equal(t, "Foo Bar Baz", ToTitleCaseNoLower("foo bar baz"))
	assert.Equal(t, "FOO BAR BAZ", ToTitleCaseNoLower("FOO BAR BAZ"))
	assert.Equal(t, "Http Response", ToTitleCaseNoLower("http response"))
	assert.Equal(t, "JSON Parser", ToTitleCaseNoLower("JSON parser"))
	assert.Equal(t, "Json Parser", ToTitleCaseNoLower("json parser"))
}
