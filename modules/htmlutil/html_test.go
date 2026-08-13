// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package htmlutil

import (
	"bytes"
	"html/template"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testStringer struct{}

func (t testStringer) String() string {
	return "&StringMethod"
}

func TestHTMLFormat(t *testing.T) {
	assert.Equal(t, template.HTML("<a>&lt; < 1</a>"), HTMLFormat("<a>%s %s %d</a>", "<", template.HTML("<"), 1))
	assert.Equal(t, template.HTML("%!s(<nil>)"), HTMLFormat("%s", nil))
	assert.Equal(t, template.HTML("&lt;&gt;"), HTMLFormat("%s", template.URL("<>")))
	assert.Equal(t, template.HTML("&amp;StringMethod &amp;StringMethod"), HTMLFormat("%s %s", testStringer{}, &testStringer{}))
}

func TestHTMLBuilder(t *testing.T) {
	b := &HTMLBuilder{}
	b.WriteString("<").WriteHTML("<hr>").WriteFormat("<span>%s%s</span>", ">", EscapeString(">"))
	assert.Equal(t, "&lt;<hr><span>&gt;&gt;</span>", b.String())
	assert.Equal(t, template.HTML("&lt;<hr><span>&gt;&gt;</span>"), b.HTMLString())
}

func TestParseSizeAndClass(t *testing.T) {
	t.Run("returns defaults when no args provided", func(t *testing.T) {
		size, class := ParseSizeAndClass(24, "default")
		assert.Equal(t, 24, size)
		assert.Equal(t, "default", class)
	})

	t.Run("overrides size when provided", func(t *testing.T) {
		size, class := ParseSizeAndClass(24, "default", 48)
		assert.Equal(t, 48, size)
		assert.Equal(t, "default", class)
	})

	t.Run("zero size keeps default", func(t *testing.T) {
		size, class := ParseSizeAndClass(24, "default", 0)
		assert.Equal(t, 24, size)
		assert.Equal(t, "default", class)
	})

	t.Run("ignores non-int size arg", func(t *testing.T) {
		size, class := ParseSizeAndClass(24, "default", "not-an-int")
		assert.Equal(t, 24, size)
		assert.Equal(t, "default", class)
	})

	t.Run("class arg appends to default", func(t *testing.T) {
		size, class := ParseSizeAndClass(24, "default", 48, "extra")
		assert.Equal(t, 48, size)
		assert.Equal(t, "default extra", class)
	})

	t.Run("empty class arg keeps default", func(t *testing.T) {
		size, class := ParseSizeAndClass(24, "default", 48, "")
		assert.Equal(t, 48, size)
		assert.Equal(t, "default", class)
	})

	t.Run("nil default class starts fresh", func(t *testing.T) {
		size, class := ParseSizeAndClass(24, "", 0, "only")
		assert.Equal(t, 24, size)
		assert.Equal(t, "only", class)
	})

	t.Run("ignores extra args beyond second", func(t *testing.T) {
		size, class := ParseSizeAndClass(24, "default", 32, "cls", "ignored")
		assert.Equal(t, 32, size)
		assert.Equal(t, "default cls", class)
	})
}

func TestHTMLPrint(t *testing.T) {
	var buf bytes.Buffer
	n, err := HTMLPrint(&buf, "<hr>")
	require.NoError(t, err)
	assert.Equal(t, 4, n)
	assert.Equal(t, "<hr>", buf.String())
}

func TestHTMLPrintf(t *testing.T) {
	var buf bytes.Buffer
	n, err := HTMLPrintf(&buf, `<a href="%s">%s</a>`, "/q?x=1&y=2", "go")
	require.NoError(t, err)
	assert.True(t, n > 0)
	assert.Equal(t, `<a href="/q?x=1&amp;y=2">go</a>`, buf.String())
}

func TestHTMLPrintTag(t *testing.T) {
	t.Run("tag without attributes", func(t *testing.T) {
		var buf bytes.Buffer
		n, err := HTMLPrintTag(&buf, "br", nil)
		require.NoError(t, err)
		assert.Equal(t, 4, n)
		assert.Equal(t, "<br>", buf.String())
	})

	t.Run("tag with attributes", func(t *testing.T) {
		var buf bytes.Buffer
		n, err := HTMLPrintTag(&buf, "input", map[string]string{
			"type": "text",
			"name": "me&you",
		})
		require.NoError(t, err)
		assert.True(t, n > 0)
		out := buf.String()
		assert.Contains(t, out, "<input ")
		assert.Contains(t, out, `type="text"`)
		assert.Contains(t, out, `name="me&amp;you"`)
		assert.Contains(t, out, ">")
	})

	t.Run("escapes attribute key", func(t *testing.T) {
		var buf bytes.Buffer
		_, err := HTMLPrintTag(&buf, "x", map[string]string{"a\"b": "v"})
		require.NoError(t, err)
		assert.Contains(t, buf.String(), `a&#34;b="v"`)
	})
}

func TestEscapeString(t *testing.T) {
	assert.Equal(t, template.HTML("a &amp; b"), EscapeString("a & b"))
	assert.Equal(t, template.HTML(""), EscapeString(""))
	assert.Equal(t, template.HTML("&lt;tag&gt;"), EscapeString("<tag>"))
}
