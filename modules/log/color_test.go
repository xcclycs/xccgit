// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package log

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestColorBytes_Empty(t *testing.T) {
	got := ColorBytes()
	assert.Equal(t, []byte("\033[1m"), got, "empty attrs should default to Bold (1)")
}

func TestColorBytes_SingleAttribute(t *testing.T) {
	got := ColorBytes(FgRed)
	assert.Equal(t, []byte("\033[31m"), got)

	got = ColorBytes(Bold)
	assert.Equal(t, []byte("\033[1m"), got)

	got = ColorBytes(Reset)
	assert.Equal(t, []byte("\033[0m"), got)
}

func TestColorBytes_MultipleAttributes(t *testing.T) {
	got := ColorBytes(Bold, FgRed, BgBlue)
	assert.Equal(t, []byte("\033[1;31;44m"), got)

	got = ColorBytes(FgHiGreen, Underline)
	assert.Equal(t, []byte("\033[92;4m"), got)
}

func TestColoredValue_Value(t *testing.T) {
	cv := NewColoredValue(42, FgRed)
	assert.Equal(t, 42, cv.Value())

	cv = NewColoredValue("hello", Bold)
	assert.Equal(t, "hello", cv.Value())
}

func TestColoredValue_Format(t *testing.T) {
	cv := NewColoredValue("hi", FgCyan)
	s := fmt.Sprintf("%v", cv)
	assert.Contains(t, s, "\033[36m")
	assert.Contains(t, s, "hi")
	assert.Contains(t, s, "\033[0m")
}

func TestColoredValue_FormatMultipleColors(t *testing.T) {
	cv := NewColoredValue(123, Bold, FgYellow)
	s := fmt.Sprintf("%d", cv)
	assert.Contains(t, s, "\033[1;33m")
	assert.Contains(t, s, "123")
	assert.Contains(t, s, "\033[0m")
}

func TestColoredValue_FormatString(t *testing.T) {
	cv := NewColoredValue("test", FgGreen)
	s := fmt.Sprintf("%s", cv)
	assert.Contains(t, s, "test")
}

func TestColoredValue_FormatNoColors(t *testing.T) {
	cv := NewColoredValue("plain")
	s := fmt.Sprintf("%v", cv)
	assert.Contains(t, s, "plain")
	assert.Contains(t, s, "\033[1m")
	assert.Contains(t, s, "\033[0m")
}
