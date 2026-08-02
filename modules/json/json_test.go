// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package json

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGiteaDBJSONUnmarshal(t *testing.T) {
	var m map[any]any
	err := UnmarshalHandleDoubleEncode(nil, &m)
	assert.NoError(t, err)
	err = UnmarshalHandleDoubleEncode([]byte(""), &m)
	assert.NoError(t, err)
}

func TestUnmarshalHandleDoubleEncode_NormalJSON(t *testing.T) {
	var result map[string]any
	err := UnmarshalHandleDoubleEncode([]byte(`{"key":"value"}`), &result)
	assert.NoError(t, err)
	assert.Equal(t, "value", result["key"])
}

func TestUnmarshalHandleDoubleEncode_BOMPrefix(t *testing.T) {
	// UTF-16 LE BOM prefix (0xFF 0xFE) followed by valid JSON bytes
	input := []byte{0xff, 0xfe}
	input = append(input, []byte(`{"a":1}`)...)
	var result map[string]any
	err := UnmarshalHandleDoubleEncode(input, &result)
	assert.NoError(t, err)
	assert.Equal(t, float64(1), result["a"])
}

func TestUnmarshalHandleDoubleEncode_InvalidJSON(t *testing.T) {
	var result map[string]any
	err := UnmarshalHandleDoubleEncode([]byte(`{invalid}`), &result)
	assert.Error(t, err)
}

func TestUnmarshalHandleDoubleEncode_Array(t *testing.T) {
	var result []any
	err := UnmarshalHandleDoubleEncode([]byte(`[1,2,3]`), &result)
	assert.NoError(t, err)
	assert.Equal(t, []any{float64(1), float64(2), float64(3)}, result)
}

func TestIndent(t *testing.T) {
	buf := &bytes.Buffer{}
	err := Indent(buf, []byte(`{"a":1}`), ">", "  ")
	assert.NoError(t, err)
	assert.Equal(t, `{
>  "a": 1
>}`, buf.String())
}
