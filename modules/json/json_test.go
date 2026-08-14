// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package json

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnmarshalHandleDoubleEncode(t *testing.T) {
	t.Run("nil input", func(t *testing.T) {
		var m map[string]any
		err := UnmarshalHandleDoubleEncode(nil, &m)
		assert.NoError(t, err)
	})

	t.Run("empty input", func(t *testing.T) {
		var m map[string]any
		err := UnmarshalHandleDoubleEncode([]byte(""), &m)
		assert.NoError(t, err)
	})

	t.Run("valid normal json object", func(t *testing.T) {
		var m map[string]any
		err := UnmarshalHandleDoubleEncode([]byte(`{"key":"value","n":42}`), &m)
		require.NoError(t, err)
		assert.Equal(t, "value", m["key"])
		assert.Equal(t, float64(42), m["n"])
	})

	t.Run("valid json array", func(t *testing.T) {
		var arr []int
		err := UnmarshalHandleDoubleEncode([]byte(`[1,2,3]`), &arr)
		require.NoError(t, err)
		assert.Equal(t, []int{1, 2, 3}, arr)
	})

	t.Run("invalid json returns error", func(t *testing.T) {
		var m map[string]any
		err := UnmarshalHandleDoubleEncode([]byte("not json at all"), &m)
		assert.Error(t, err)
	})

	t.Run("BOM prefix 0xFF 0xFE on normal json - path 3 recovery", func(t *testing.T) {
		withBOM := append([]byte{0xff, 0xfe}, []byte(`{"x":1}`)...)
		var m map[string]any
		err := UnmarshalHandleDoubleEncode(withBOM, &m)
		require.NoError(t, err)
		assert.Equal(t, float64(1), m["x"])
	})

	t.Run("BOM only with nothing after returns error", func(t *testing.T) {
		var m map[string]any
		err := UnmarshalHandleDoubleEncode([]byte{0xff, 0xfe}, &m)
		assert.Error(t, err)
	})

	t.Run("single byte BOM-like prefix returns error", func(t *testing.T) {
		var m map[string]any
		err := UnmarshalHandleDoubleEncode([]byte{0xff}, &m)
		assert.Error(t, err)
	})

	t.Run("parses into struct like auth source configs", func(t *testing.T) {
		type authCfg struct {
			Name   string `json:"name"`
			Host   string `json:"host"`
			Port   int    `json:"port"`
			BaseDN string `json:"base_dn"`
		}
		var cfg authCfg
		err := UnmarshalHandleDoubleEncode([]byte(`{"name":"ldap","host":"ldap.example.com","port":389,"base_dn":"dc=example"}`), &cfg)
		require.NoError(t, err)
		assert.Equal(t, "ldap", cfg.Name)
		assert.Equal(t, "ldap.example.com", cfg.Host)
		assert.Equal(t, 389, cfg.Port)
		assert.Equal(t, "dc=example", cfg.BaseDN)
	})

	t.Run("BOM-prefixed struct json recovers", func(t *testing.T) {
		type authCfg struct {
			Name string `json:"name"`
		}
		withBOM := append([]byte{0xff, 0xfe}, []byte(`{"name":"smtp"}`)...)
		var cfg authCfg
		err := UnmarshalHandleDoubleEncode(withBOM, &cfg)
		require.NoError(t, err)
		assert.Equal(t, "smtp", cfg.Name)
	})

	t.Run("unicode json works", func(t *testing.T) {
		var m map[string]any
		err := UnmarshalHandleDoubleEncode([]byte(`{"msg":"héllo 世界"}`), &m)
		require.NoError(t, err)
		assert.Equal(t, "héllo 世界", m["msg"])
	})
}

func TestMarshalIndent(t *testing.T) {
	b, err := MarshalIndent(map[string]int{"a": 1}, "", "  ")
	require.NoError(t, err)
	assert.Equal(t, "{\n  \"a\": 1\n}", string(b))
}

func TestIndent(t *testing.T) {
	buf := &bytes.Buffer{}
	err := Indent(buf, []byte(`{"a":1}`), ">", "  ")
	assert.NoError(t, err)
	assert.Equal(t, `{
>  "a": 1
>}`, buf.String())
}

func TestValid(t *testing.T) {
	assert.True(t, Valid([]byte(`{"a":1}`)))
	assert.False(t, Valid([]byte(`not json`)))
	assert.False(t, Valid(nil))
}

func TestMarshalRoundTrip(t *testing.T) {
	type record struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	src := record{Name: "Alice", Age: 30}
	data, err := Marshal(src)
	require.NoError(t, err)

	var dst record
	err = Unmarshal(data, &dst)
	require.NoError(t, err)
	assert.Equal(t, src, dst)
}

func TestEncoderDecoderRoundTrip(t *testing.T) {
	type item struct {
		ID   int    `json:"id"`
		Text string `json:"text"`
	}
	src := item{ID: 7, Text: "hello"}

	var buf bytes.Buffer
	enc := NewEncoder(&buf)
	require.NoError(t, enc.Encode(src))

	var dst item
	dec := NewDecoder(bytes.NewReader(buf.Bytes()))
	require.NoError(t, dec.Decode(&dst))
	assert.Equal(t, src, dst)

	assert.Equal(t, json.Valid(buf.Bytes()), Valid(buf.Bytes()))
}
