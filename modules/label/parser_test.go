// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package label

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestYamlParser(t *testing.T) {
	data := []byte(`labels:
  - name: priority/low
    exclusive: true
    color: "#0000ee"
    description: "Low priority"
  - name: priority/medium
    exclusive: true
    color: "0e0"
    description: "Medium priority"
  - name: priority/high
    exclusive: true
    color: "#ee0000"
    description: "High priority"
  - name: type/bug
    color: "#f00"
    description: "Bug"`)

	labels, err := parseYamlFormat("test", data)
	require.NoError(t, err)
	require.Len(t, labels, 4)
	assert.Equal(t, "priority/low", labels[0].Name)
	assert.True(t, labels[0].Exclusive)
	assert.Equal(t, "#0000ee", labels[0].Color)
	assert.Equal(t, "Low priority", labels[0].Description)
	assert.Equal(t, "priority/medium", labels[1].Name)
	assert.True(t, labels[1].Exclusive)
	assert.Equal(t, "#00ee00", labels[1].Color)
	assert.Equal(t, "Medium priority", labels[1].Description)
	assert.Equal(t, "priority/high", labels[2].Name)
	assert.True(t, labels[2].Exclusive)
	assert.Equal(t, "#ee0000", labels[2].Color)
	assert.Equal(t, "High priority", labels[2].Description)
	assert.Equal(t, "type/bug", labels[3].Name)
	assert.False(t, labels[3].Exclusive)
	assert.Equal(t, "#ff0000", labels[3].Color)
	assert.Equal(t, "Bug", labels[3].Description)
}

func TestLegacyParser(t *testing.T) {
	data := []byte(`#ee0701 bug   ;   Something is not working
#cccccc   duplicate ; This issue or pull request already exists
#84b6eb enhancement`)

	labels, err := parseLegacyFormat("test", data)
	require.NoError(t, err)
	require.Len(t, labels, 3)
	assert.Equal(t, "bug", labels[0].Name)
	assert.False(t, labels[0].Exclusive)
	assert.Equal(t, "#ee0701", labels[0].Color)
	assert.Equal(t, "Something is not working", labels[0].Description)
	assert.Equal(t, "duplicate", labels[1].Name)
	assert.False(t, labels[1].Exclusive)
	assert.Equal(t, "#cccccc", labels[1].Color)
	assert.Equal(t, "This issue or pull request already exists", labels[1].Description)
	assert.Equal(t, "enhancement", labels[2].Name)
	assert.False(t, labels[2].Exclusive)
	assert.Equal(t, "#84b6eb", labels[2].Color)
	assert.Empty(t, labels[2].Description)
}

func TestErrTemplateLoad_IsErrTemplateLoad(t *testing.T) {
	// The IsErrTemplateLoad helper must correctly identify the typed error
	// so callers can branch on it (e.g. to render a "labels failed to load" UI).
	original := ErrTemplateLoad{TemplateFile: "bad.yaml", OriginalError: assert.AnError}
	assert.True(t, IsErrTemplateLoad(original))
	assert.False(t, IsErrTemplateLoad(assert.AnError))
	assert.False(t, IsErrTemplateLoad(nil))
}

func TestErrTemplateLoad_Error(t *testing.T) {
	// The message must include the file name and the underlying error so
	// operators can diagnose the bad template file from logs.
	err := ErrTemplateLoad{TemplateFile: "missing.yaml", OriginalError: assert.AnError}
	msg := err.Error()
	assert.Contains(t, msg, "missing.yaml")
	assert.Contains(t, msg, assert.AnError.Error())
}

func TestYamlParser_Invalid(t *testing.T) {
	t.Run("malformed yaml", func(t *testing.T) {
		_, err := parseYamlFormat("bad.yaml", []byte("labels: : :"))
		require.Error(t, err)
		// A yaml syntax error is propagated as-is, not wrapped in ErrTemplateLoad.
		assert.False(t, IsErrTemplateLoad(err))
	})

	t.Run("missing name", func(t *testing.T) {
		_, err := parseYamlFormat("no-name.yaml", []byte(`labels:
  - color: "#ff0000"
`))
		require.Error(t, err)
		assert.True(t, IsErrTemplateLoad(err))
		assert.Contains(t, err.Error(), "name and color are required")
	})

	t.Run("missing color", func(t *testing.T) {
		_, err := parseYamlFormat("no-color.yaml", []byte(`labels:
  - name: bug
`))
		require.Error(t, err)
		assert.True(t, IsErrTemplateLoad(err))
		assert.Contains(t, err.Error(), "name and color are required")
	})

	t.Run("bad color", func(t *testing.T) {
		_, err := parseYamlFormat("bad-color.yaml", []byte(`labels:
  - name: bug
    color: "not-a-color"
`))
		require.Error(t, err)
		assert.True(t, IsErrTemplateLoad(err))
		assert.Contains(t, err.Error(), "bad HTML color code")
		assert.Contains(t, err.Error(), "not-a-color")
	})

	t.Run("color is trimmed", func(t *testing.T) {
		// The parser trims surrounding whitespace from the color before validation.
		labels, err := parseYamlFormat("ok.yaml", []byte(`labels:
  - name: bug
    color: "  #ff0000  "
`))
		require.NoError(t, err)
		require.Len(t, labels, 1)
		assert.Equal(t, "#ff0000", labels[0].Color)
	})
}

func TestLegacyParser_Invalid(t *testing.T) {
	t.Run("malformed line", func(t *testing.T) {
		// A line without a space between color and name is malformed.
		_, err := parseLegacyFormat("bad.txt", []byte("#ff0000no-space"))
		require.Error(t, err)
		assert.True(t, IsErrTemplateLoad(err))
		assert.Contains(t, err.Error(), "malformed")
	})

	t.Run("bad color", func(t *testing.T) {
		// "not-a-color" is not a valid HTML color, so the parser must reject it.
		_, err := parseLegacyFormat("bad-color.txt", []byte("not-a-color name"))
		require.Error(t, err)
		assert.True(t, IsErrTemplateLoad(err))
		assert.Contains(t, err.Error(), "bad HTML color code")
	})
}

func TestLoadTemplateDescription_PropagatesError(t *testing.T) {
	// LoadTemplateDescription is a public helper that joins label names with
	// commas. It must not silently swallow errors from LoadTemplateFile.
	_, err := LoadTemplateDescription("does-not-exist.yaml")
	require.Error(t, err)
	assert.True(t, IsErrTemplateLoad(err))
}
