// Copyright 2022 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToSnakeCase(t *testing.T) {
	cases := map[string]string{
		// all old cases from the legacy package
		"HTTPServer":         "http_server",
		"_camelCase":         "_camel_case",
		"NoHTTPS":            "no_https",
		"Wi_thF":             "wi_th_f",
		"_AnotherTES_TCaseP": "_another_tes_t_case_p",
		"ALL":                "all",
		"_HELLO_WORLD_":      "_hello_world_",
		"HELLO_WORLD":        "hello_world",
		"HELLO____WORLD":     "hello____world",
		"TW":                 "tw",
		"_C":                 "_c",

		"  sentence case  ": "__sentence_case__",
		" Mixed-hyphen case _and SENTENCE_case and UPPER-case": "_mixed_hyphen_case__and_sentence_case_and_upper_case",

		// new cases
		" ":        "_",
		"A":        "a",
		"A0":       "a0",
		"a0":       "a0",
		"Aa0":      "aa0",
		"啊":        "啊",
		"A啊":       "a啊",
		"Aa啊b":     "aa啊b",
		"A啊B":      "a啊_b",
		"Aa啊B":     "aa啊_b",
		"TheCase2": "the_case2",
		"ObjIDs":   "obj_i_ds", // the strange database column name which already exists
	}
	for input, expected := range cases {
		assert.Equal(t, expected, ToSnakeCase(input))
	}
}

func TestSplitTrimSpace(t *testing.T) {
	assert.Equal(t, []string{"a", "b", "c"}, SplitTrimSpace("a\nb\nc", "\n"))
	assert.Equal(t, []string{"a", "b"}, SplitTrimSpace("\r\na\n\r\nb\n\n", "\n"))
}

func TestAsciiEqualFold(t *testing.T) {
	tests := []struct {
		name string
		s, t string
		want bool
	}{
		{"both empty", "", "", true},
		{"same string", "hello", "hello", true},
		{"single char upper lower", "A", "a", true},
		{"single char lower upper", "a", "A", true},
		{"all upper vs all lower", "HELLO", "hello", true},
		{"mixed case equal", "HeLLo", "hEllO", true},
		{"different lengths", "abc", "ab", false},
		{"different lengths reverse", "ab", "abc", false},
		{"same length different content", "abc", "abd", false},
		{"non-letter chars unchanged", "hello-123_WORLD", "HELLO-123_world", true},
		{"numbers differ", "abc1", "abc2", false},
		{"symbols differ", "a!b", "a@b", false},
		{"unicode not folded", "é", "É", false},
		{"extended ascii not folded", "ñ", "Ñ", false},
		{"space sensitive", "a b", "ab", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, AsciiEqualFold(tt.s, tt.t))
		})
	}
}

func TestAsciiLower(t *testing.T) {
	tests := []struct {
		input byte
		want  byte
	}{
		{'A', 'a'},
		{'Z', 'z'},
		{'a', 'a'},
		{'z', 'z'},
		{'0', '0'},
		{' ', ' '},
		{'@', '@'},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, asciiLower(tt.input))
	}
}
