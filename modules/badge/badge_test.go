// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package badge

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateBadge_Basic(t *testing.T) {
	b := GenerateBadge("build", "passing", "#4c1")

	assert.Equal(t, "build", b.Label.Text())
	assert.Equal(t, "passing", b.Message.Text())
	assert.Equal(t, "#4c1", b.Color)
	assert.Equal(t, DefaultFontFamily, b.FontFamily)
	assert.Equal(t, defaultFontSize*10, b.FontSize)

	assert.Positive(t, b.Label.Width())
	assert.Positive(t, b.Message.Width())
	assert.Equal(t, b.Label.Width()+b.Message.Width(), b.Width())

	// Label X should be at the center of its rectangle
	assert.Equal(t, b.Label.Width()*5, b.Label.X())
	// Message X calculation: lw*10 + mw*5 - 10
	assert.Equal(t, b.Label.Width()*10+b.Message.Width()*5-10, b.Message.X())
}

func TestGenerateBadge_EmptyStrings(t *testing.T) {
	b := GenerateBadge("", "", "#fff")
	assert.NotNil(t, b)
	assert.Equal(t, "", b.Label.Text())
	assert.Equal(t, "", b.Message.Text())
	// With TrimSpace on empty string, width becomes 0 + defaultOffset
	assert.Equal(t, defaultOffset, b.Label.Width())
	assert.Equal(t, defaultOffset, b.Message.Width())
}

func TestGenerateBadge_WhitespaceTrimmed(t *testing.T) {
	b := GenerateBadge("  label  ", "  msg  ", DefaultColor)
	// calculateTextWidth uses strings.TrimSpace, so internal whitespace preserved but outer trimmed
	assert.Equal(t, "  label  ", b.Label.Text()) // text is stored verbatim, only width calc trims
	assert.Equal(t, "  msg  ", b.Message.Text())
}

func TestText_TextLength(t *testing.T) {
	b := GenerateBadge("OK", "yes", DefaultColor)
	// TextLength = (width - defaultOffset) * 10
	assert.Equal(t, (b.Label.Width()-defaultOffset)*10, b.Label.TextLength())
	assert.Equal(t, (b.Message.Width()-defaultOffset)*10, b.Message.TextLength())
}

func TestGenerateBadge_UnknownFallback(t *testing.T) {
	// A Chinese character that's not in the DejaVu glyph data should fall back to 'm' width
	mWidth := int(GlobalVars().DejaVuGlyphWidthData['m'])
	b := GenerateBadge("测试", "", DefaultColor)
	// Both chars fall back to 'm' width since neither is in width table
	assert.Equal(t, mWidth*2+defaultOffset, b.Label.Width())
}

func TestGenerateBadge_ControlCharactersIgnored(t *testing.T) {
	// Non-printable characters should contribute 0 to width
	b := GenerateBadge("\x00\x01AB", "", DefaultColor)
	vars := GlobalVars()
	expectedWidth := int(vars.DejaVuGlyphWidthData['A']) + int(vars.DejaVuGlyphWidthData['B']) + defaultOffset
	assert.Equal(t, expectedWidth, b.Label.Width())
}

func TestGlobalVars_StatusColorMap(t *testing.T) {
	v := GlobalVars()

	// All styles present
	assert.Contains(t, v.AllStyles, StyleFlat)
	assert.Contains(t, v.AllStyles, StyleFlatSquare)
	assert.Len(t, v.AllStyles, 2)

	// Color map covers the known actions statuses
	// Use map key existence check (unordered, but completeness)
	assert.NotEmpty(t, v.StatusColorMap)

	// Each mapped status produces a non-empty hex color
	for status, color := range v.StatusColorMap {
		assert.NotEmpty(t, color, "status %v should map to a color", status)
	}
}

func TestConstants(t *testing.T) {
	assert.Equal(t, "flat", StyleFlat)
	assert.Equal(t, "flat-square", StyleFlatSquare)
	assert.Equal(t, "#9f9f9f", DefaultColor)
	assert.Equal(t, "DejaVu Sans,Verdana,Geneva,sans-serif", DefaultFontFamily)
	assert.Equal(t, "flat", DefaultStyle)
	assert.Equal(t, 10, defaultOffset)
	assert.Equal(t, 11, defaultFontSize)
}
