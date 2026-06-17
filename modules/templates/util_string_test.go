// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package templates

import (
	"html/template"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringUtils_ToString(t *testing.T) {
	su := NewStringUtils()

	testCases := []struct {
		name     string
		input    any
		expected string
	}{
		{"string", "hello", "hello"},
		{"html template", template.HTML("<div>test</div>"), "<div>test</div>"},
		{"int", 42, "42"},
		{"float", 3.14, "3.14"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"nil", nil, "<nil>"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := su.ToString(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestStringUtils_HasPrefix(t *testing.T) {
	su := NewStringUtils()

	testCases := []struct {
		name     string
		s        string
		prefix   string
		expected bool
	}{
		{"has prefix", "hello world", "hello", true},
		{"no prefix", "hello world", "world", false},
		{"empty string", "", "prefix", false},
		{"empty prefix", "hello", "", true},
		{"same string", "test", "test", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := su.HasPrefix(tc.s, tc.prefix)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestStringUtils_Contains(t *testing.T) {
	su := NewStringUtils()

	testCases := []struct {
		name     string
		s        string
		substr   string
		expected bool
	}{
		{"contains", "hello world", "world", true},
		{"not contains", "hello world", "foo", false},
		{"empty string", "", "test", false},
		{"empty substr", "hello", "", true},
		{"same string", "test", "test", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := su.Contains(tc.s, tc.substr)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestStringUtils_Split(t *testing.T) {
	su := NewStringUtils()

	testCases := []struct {
		name     string
		s        string
		sep      string
		expected []string
	}{
		{"split by comma", "a,b,c", ",", []string{"a", "b", "c"}},
		{"split by space", "hello world", " ", []string{"hello", "world"}},
		{"no separator", "hello", ",", []string{"hello"}},
		{"empty string", "", ",", []string{""}},
		{"trailing separator", "a,b,c,", ",", []string{"a", "b", "c", ""}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := su.Split(tc.s, tc.sep)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestStringUtils_Join(t *testing.T) {
	su := NewStringUtils()

	testCases := []struct {
		name     string
		a        []string
		sep      string
		expected string
	}{
		{"join with comma", []string{"a", "b", "c"}, ",", "a,b,c"},
		{"join with space", []string{"hello", "world"}, " ", "hello world"},
		{"empty slice", []string{}, ",", ""},
		{"single element", []string{"test"}, ",", "test"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := su.Join(tc.a, tc.sep)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestStringUtils_Cut(t *testing.T) {
	su := NewStringUtils()

	testCases := []struct {
		name         string
		s            string
		sep          string
		expected     []any
	}{
		{"cut found", "hello=world", "=", []any{"hello", "world", true}},
		{"cut not found", "hello world", "=", []any{"hello world", "", false}},
		{"empty string", "", "=", []any{"", "", false}},
		{"separator at start", "=hello", "=", []any{"", "hello", true}},
		{"separator at end", "hello=", "=", []any{"hello", "", true}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := su.Cut(tc.s, tc.sep)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestStringUtils_EllipsisString(t *testing.T) {
	su := NewStringUtils()

	testCases := []struct {
		name       string
		s          string
		maxLength  int
		expected   string
	}{
		{"shorter than max", "hello", 10, "hello"},
		{"equal to max", "hello", 5, "hello"},
		{"longer than max", "hello world", 8, "hello w..."},
		{"empty string", "", 10, ""},
		{"max length 0", "hello", 0, ""},
		{"max length 1", "hello", 1, "h"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := su.EllipsisString(tc.s, tc.maxLength)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestStringUtils_ToUpper(t *testing.T) {
	su := NewStringUtils()

	testCases := []struct {
		name     string
		s        string
		expected string
	}{
		{"lowercase", "hello", "HELLO"},
		{"uppercase", "HELLO", "HELLO"},
		{"mixed case", "Hello World", "HELLO WORLD"},
		{"empty string", "", ""},
		{"special chars", "test@123", "TEST@123"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := su.ToUpper(tc.s)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestStringUtils_TrimPrefix(t *testing.T) {
	su := NewStringUtils()

	testCases := []struct {
		name     string
		s        string
		prefix   string
		expected string
	}{
		{"has prefix", "hello world", "hello ", "world"},
		{"no prefix", "hello world", "foo", "hello world"},
		{"empty string", "", "prefix", ""},
		{"empty prefix", "hello", "", "hello"},
		{"same string", "test", "test", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := su.TrimPrefix(tc.s, tc.prefix)
			assert.Equal(t, tc.expected, result)
		})
	}
}