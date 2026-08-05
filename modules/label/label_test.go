// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package label

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeColor(t *testing.T) {
	tests := []struct {
		name    string
		color   string
		want    string
		wantErr bool
	}{
		{
			name:    "6-digit lowercase hex with hash",
			color:   "#ff0000",
			want:    "#ff0000",
			wantErr: false,
		},
		{
			name:    "6-digit uppercase hex with hash - normalized to lower",
			color:   "#FF00AA",
			want:    "#ff00aa",
			wantErr: false,
		},
		{
			name:    "6-digit mixed case hex",
			color:   "#AbCdEf",
			want:    "#abcdef",
			wantErr: false,
		},
		{
			name:    "3-digit lowercase hex with hash - expanded to 6",
			color:   "#f00",
			want:    "#ff0000",
			wantErr: false,
		},
		{
			name:    "3-digit uppercase with hash",
			color:   "#ABC",
			want:    "#aabbcc",
			wantErr: false,
		},
		{
			name:    "6-digit hex without leading hash - hash added",
			color:   "123456",
			want:    "#123456",
			wantErr: false,
		},
		{
			name:    "3-digit hex without leading hash - hash added and expanded",
			color:   "abc",
			want:    "#aabbcc",
			wantErr: false,
		},
		{
			name:    "whitespace trimmed before processing",
			color:   "  #aBc123  ",
			want:    "#abc123",
			wantErr: false,
		},
		{
			name:    "whitespace only 6-digit",
			color:   "  deadbe  ",
			want:    "#deadbe",
			wantErr: false,
		},
		{
			name:    "all zeros",
			color:   "#000000",
			want:    "#000000",
			wantErr: false,
		},
		{
			name:    "all fives - 3 digit shorthand",
			color:   "555",
			want:    "#555555",
			wantErr: false,
		},
		// Invalid cases
		{
			name:    "empty string",
			color:   "",
			want:    "",
			wantErr: true,
		},
		{
			name:    "only whitespace",
			color:   "   \t\n  ",
			want:    "",
			wantErr: true,
		},
		{
			name:    "7-digit hex (invalid length)",
			color:   "#1234567",
			want:    "",
			wantErr: true,
		},
		{
			name:    "5-digit hex (invalid length)",
			color:   "#12345",
			want:    "",
			wantErr: true,
		},
		{
			name:    "4-digit hex with hash (invalid - shorthand is only 3)",
			color:   "#1234",
			want:    "",
			wantErr: true,
		},
		{
			name:    "2-digit hex - invalid",
			color:   "#12",
			want:    "",
			wantErr: true,
		},
		{
			name:    "1-digit hex - invalid",
			color:   "#1",
			want:    "",
			wantErr: true,
		},
		{
			name:    "non-hex characters in 6-digit",
			color:   "#gggggg",
			want:    "",
			wantErr: true,
		},
		{
			name:    "non-hex characters in 3-digit",
			color:   "#xyz",
			want:    "",
			wantErr: true,
		},
		{
			name:    "named color not supported",
			color:   "red",
			want:    "",
			wantErr: true,
		},
		{
			name:    "rgb() format not supported",
			color:   "rgb(255,0,0)",
			want:    "",
			wantErr: true,
		},
		{
			name:    "hash only",
			color:   "#",
			want:    "",
			wantErr: true,
		},
		{
			name:    "8-digit with alpha - not supported",
			color:   "#ff0000ff",
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeColor(tt.color)
			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, "", got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestParseYamlFormat_EmptyNameOrColor(t *testing.T) {
	// Missing name
	data := []byte(`labels:
  - color: "#ff0000"
    description: "No name"`)
	labels, err := parseYamlFormat("test.yaml", data)
	require.Error(t, err)
	assert.Nil(t, labels)
	_, ok := err.(ErrTemplateLoad)
	assert.True(t, ok, "expected ErrTemplateLoad, got %T", err)

	// Missing color
	data2 := []byte(`labels:
  - name: "no-color-label"
    description: "No color"`)
	labels2, err := parseYamlFormat("test.yaml", data2)
	require.Error(t, err)
	assert.Nil(t, labels2)

	// Empty name string
	data3 := []byte(`labels:
  - name: ""
    color: "#fff"`)
	labels3, err := parseYamlFormat("test.yaml", data3)
	require.Error(t, err)
	assert.Nil(t, labels3)

	// Empty color string
	data4 := []byte(`labels:
  - name: "good-name"
    color: ""`)
	labels4, err := parseYamlFormat("test.yaml", data4)
	require.Error(t, err)
	assert.Nil(t, labels4)
}

func TestParseYamlFormat_BadColor(t *testing.T) {
	data := []byte(`labels:
  - name: "bad-color"
    color: "not-a-color"`)
	labels, err := parseYamlFormat("bad.yaml", data)
	require.Error(t, err)
	assert.Nil(t, labels)
	var e ErrTemplateLoad
	require.ErrorAs(t, err, &e)
	assert.Equal(t, "bad.yaml", e.TemplateFile)
}

func TestParseLegacyFormat_MalformedLine(t *testing.T) {
	// Line with only color, no label name (missing space separator)
	data := []byte("#ff0000")
	labels, err := parseLegacyFormat("test.txt", data)
	require.Error(t, err)
	assert.Nil(t, labels)
	_, ok := err.(ErrTemplateLoad)
	assert.True(t, ok)

	// Bad color in legacy format
	data2 := []byte("not-a-color mylabel ; description")
	labels2, err := parseLegacyFormat("test.txt", data2)
	require.Error(t, err)
	assert.Nil(t, labels2)
}

func TestParseLegacyFormat_SkipsEmptyLines(t *testing.T) {
	data := []byte("\n\n#ff0000 label1 ; desc1\n\n\n#00ff00 label2\n\n")
	labels, err := parseLegacyFormat("multi-blank.txt", data)
	require.NoError(t, err)
	require.Len(t, labels, 2)
	assert.Equal(t, "label1", labels[0].Name)
	assert.Equal(t, "#ff0000", labels[0].Color)
	assert.Equal(t, "desc1", labels[0].Description)
	assert.Equal(t, "label2", labels[1].Name)
	assert.Equal(t, "#00ff00", labels[1].Color)
	assert.Empty(t, labels[1].Description)
}

func TestIsErrTemplateLoad(t *testing.T) {
	e := ErrTemplateLoad{TemplateFile: "x.yaml", OriginalError: nil}
	assert.True(t, IsErrTemplateLoad(e))
	assert.False(t, IsErrTemplateLoad(nil))
	assert.False(t, IsErrTemplateLoad(assert.AnError))
}

func TestErrTemplateLoad_Error(t *testing.T) {
	e := ErrTemplateLoad{TemplateFile: "labels.yaml", OriginalError: assert.AnError}
	msg := e.Error()
	assert.Contains(t, msg, "labels.yaml")
	assert.Contains(t, msg, "failed to load label template file")
}
