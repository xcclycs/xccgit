// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package json

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGiteaDBJSONUnmarshal(t *testing.T) {
	var m map[string]any
	err := UnmarshalHandleDoubleEncode(nil, &m)
	assert.NoError(t, err)
	err = UnmarshalHandleDoubleEncode([]byte(""), &m)
	assert.NoError(t, err)
}

func TestIndent(t *testing.T) {
	buf := &bytes.Buffer{}
	err := Indent(buf, []byte(`{"a":1}`), ">", "  ")
	assert.NoError(t, err)
	assert.Equal(t, `{
>  "a": 1
>}`, buf.String())
}

func TestUnmarshalHandleDoubleEncode_NormalJSON(t *testing.T) {
	type tc struct {
		name   string
		input  string
		target any
		check  func(t *testing.T)
	}

	var s string
	var i int
	var m map[string]any
	var arr []int

	tests := []tc{
		{
			name:   "string value",
			input:  `"hello world"`,
			target: &s,
			check: func(t *testing.T) {
				assert.Equal(t, "hello world", s)
			},
		},
		{
			name:   "integer value",
			input:  `42`,
			target: &i,
			check: func(t *testing.T) {
				assert.Equal(t, 42, i)
			},
		},
		{
			name:   "simple object",
			input:  `{"key":"value","num":123}`,
			target: &m,
			check: func(t *testing.T) {
				assert.Equal(t, "value", m["key"])
				assert.Equal(t, float64(123), m["num"])
			},
		},
		{
			name:   "array of ints",
			input:  `[1,2,3,4,5]`,
			target: &arr,
			check: func(t *testing.T) {
				assert.Equal(t, []int{1, 2, 3, 4, 5}, arr)
			},
		},
		{
			name:   "nested object",
			input:  `{"outer":{"inner":"deep"}}`,
			target: &m,
			check: func(t *testing.T) {
				outer, ok := m["outer"].(map[string]any)
				assert.True(t, ok)
				assert.Equal(t, "deep", outer["inner"])
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := UnmarshalHandleDoubleEncode([]byte(tc.input), tc.target)
			assert.NoError(t, err)
			tc.check(t)
		})
	}
}

func encodeAsUTF16LE(s string) []byte {
	var buf bytes.Buffer
	for _, rn := range s {
		temp := make([]byte, 2)
		binary.LittleEndian.PutUint16(temp, uint16(rn))
		buf.Write(temp)
	}
	return buf.Bytes()
}

func TestUnmarshalHandleDoubleEncode_UTF16LE_DoubleEncoded(t *testing.T) {
	// Simulate the xorm double-encode bug: JSON string encoded as UTF-16 LE bytes
	originalJSON := `{"name":"test","count":5}`
	utf16Bytes := encodeAsUTF16LE(originalJSON)

	var m map[string]any
	err := UnmarshalHandleDoubleEncode(utf16Bytes, &m)
	assert.NoError(t, err)
	assert.Equal(t, "test", m["name"])
	assert.Equal(t, float64(5), m["count"])
}

func TestUnmarshalHandleDoubleEncode_UTF16LE_WithBOM(t *testing.T) {
	// UTF-16 LE with BOM prefix 0xff 0xfe
	originalJSON := `{"id":1,"active":true}`
	utf16Bytes := encodeAsUTF16LE(originalJSON)
	withBOM := append([]byte{0xff, 0xfe}, utf16Bytes...)

	var m map[string]any
	err := UnmarshalHandleDoubleEncode(withBOM, &m)
	assert.NoError(t, err)
	assert.Equal(t, float64(1), m["id"])
	assert.Equal(t, true, m["active"])
}

func TestUnmarshalHandleDoubleEncode_BOMOnlyPrefix(t *testing.T) {
	// Valid JSON with just BOM prefix (no double encoding, just BOM garbage)
	jsonWithBOM := append([]byte{0xff, 0xfe}, []byte(`{"bare":"bom"}`)...)

	var m map[string]any
	err := UnmarshalHandleDoubleEncode(jsonWithBOM, &m)
	assert.NoError(t, err)
	assert.Equal(t, "bom", m["bare"])
}

func TestUnmarshalHandleDoubleEncode_UTF16LE_StringValue(t *testing.T) {
	// Double-encoded string value (not an object)
	original := `"simple string"`
	utf16Bytes := encodeAsUTF16LE(original)

	var s string
	err := UnmarshalHandleDoubleEncode(utf16Bytes, &s)
	assert.NoError(t, err)
	assert.Equal(t, "simple string", s)
}

func TestUnmarshalHandleDoubleEncode_UTF16LE_UnicodeValues(t *testing.T) {
	// UTF-16 LE with unicode characters within BMP (rune <= 0xffff)
	originalJSON := `{"emoji":"héllo","path":"C:\\用户"}`
	utf16Bytes := encodeAsUTF16LE(originalJSON)

	var m map[string]any
	err := UnmarshalHandleDoubleEncode(utf16Bytes, &m)
	assert.NoError(t, err)
	assert.Equal(t, "héllo", m["emoji"])
	assert.Equal(t, `C:\用户`, m["path"])
}

func TestUnmarshalHandleDoubleEncode_InvalidJSON(t *testing.T) {
	var m map[string]any

	// Plain invalid JSON (not recoverable via any path)
	err := UnmarshalHandleDoubleEncode([]byte("{not valid json}"), &m)
	assert.Error(t, err)

	// Garbage bytes (no valid recovery path)
	err = UnmarshalHandleDoubleEncode([]byte{0x01, 0x02, 0x03, 0x04}, &m)
	assert.Error(t, err)
}

func TestUnmarshalHandleDoubleEncode_AstralRunes_NoRecovery(t *testing.T) {
	// If the data contains a rune > 0xffff, the utf16-le path sets ok=false
	// Then only the BOM-stripping path remains. If that also fails, error returns.
	// Use a BOM-prefixed but still invalid non-json payload with large codepoints.
	// We craft bytes that:
	//   - First json.Unmarshal fails
	//   - The string(bs) iteration has a rune > 0xffff (so UTF-16 LE retry is skipped)
	//   - Then BOM-strip path also fails

	// Build input: a 4-byte UTF-8 sequence (rune > 0xffff) followed by invalid json
	// "\U0001F600" is the grinning face emoji, encoded as 4 bytes in UTF-8: F0 9F 98 80
	inputWithAstral := []byte{0xf0, 0x9f, 0x98, 0x80, '{', 'n', 'o', 't', '}', 0x00}
	var m map[string]any
	err := UnmarshalHandleDoubleEncode(inputWithAstral, &m)
	assert.Error(t, err)
}

func TestMarshalUnmarshal_Roundtrip(t *testing.T) {
	type Record struct {
		Name  string   `json:"name"`
		Count int      `json:"count"`
		Tags  []string `json:"tags"`
	}

	original := Record{
		Name:  "alpha",
		Count: 42,
		Tags:  []string{"a", "b", "c"},
	}

	bs, err := Marshal(original)
	assert.NoError(t, err)

	var decoded Record
	err = Unmarshal(bs, &decoded)
	assert.NoError(t, err)
	assert.Equal(t, original, decoded)
}

func TestMarshalIndent(t *testing.T) {
	type Obj struct {
		A int    `json:"a"`
		B string `json:"b"`
	}
	bs, err := MarshalIndent(Obj{A: 1, B: "x"}, "|", "  ")
	assert.NoError(t, err)
	assert.Equal(t, `{
|  "a": 1,
|  "b": "x"
|}`, string(bs))
}

func TestValid(t *testing.T) {
	assert.True(t, Valid([]byte(`{}`)))
	assert.True(t, Valid([]byte(`[1,2,3]`)))
	assert.True(t, Valid([]byte(`"ok"`)))
	assert.False(t, Valid([]byte(`{`)))
	assert.False(t, Valid([]byte(`not json`)))
}
