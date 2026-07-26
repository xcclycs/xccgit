// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package markup

import (
	"testing"

	"gitea.dev/modules/setting"

	"github.com/stretchr/testify/assert"
)

func TestResolveLinkRelative(t *testing.T) {
	ctx := t.Context()
	setting.AppURL = "http://localhost:3000"
	assert.Equal(t, "/a", resolveLinkRelative(ctx, "/a", "", "", false))
	assert.Equal(t, "/a/b", resolveLinkRelative(ctx, "/a", "b", "", false))
	assert.Equal(t, "/a/b/c", resolveLinkRelative(ctx, "/a", "b", "c", false))
	assert.Equal(t, "/a/c", resolveLinkRelative(ctx, "/a", "b", "/c", false))
	assert.Equal(t, "/a/c#id", resolveLinkRelative(ctx, "/a", "b", "/c#id", false))
	assert.Equal(t, "/a/%2f?k=/", resolveLinkRelative(ctx, "/a", "b", "/%2f/?k=/", false))
	assert.Equal(t, "/a/b/c?k=v#id", resolveLinkRelative(ctx, "/a", "b", "c/?k=v#id", false))
	assert.Equal(t, "%invalid", resolveLinkRelative(ctx, "/a", "b", "%invalid", false))
	assert.Equal(t, "http://localhost:3000/a", resolveLinkRelative(ctx, "/a", "", "", true))

	// absolute link is returned as is
	assert.Equal(t, "mailto:user@domain.com", resolveLinkRelative(ctx, "/a", "", "mailto:user@domain.com", false))
	assert.Equal(t, "http://other/path/", resolveLinkRelative(ctx, "/a", "", "http://other/path/", false))

	// some users might have used absolute paths a lot, so if the prefix overlaps and has enough slashes, we should tolerate it
	assert.Equal(t, "/owner/repo/foo/owner/repo/foo/bar/xxx", resolveLinkRelative(ctx, "/owner/repo/foo", "", "/owner/repo/foo/bar/xxx", false))
	assert.Equal(t, "/owner/repo/foo/bar/xxx", resolveLinkRelative(ctx, "/owner/repo/foo/bar", "", "/owner/repo/foo/bar/xxx", false))
}

func TestParseRenderedLink(t *testing.T) {
	t.Run("renders default link type when no prefix", func(t *testing.T) {
		linkType, link := ParseRenderedLink("foo/bar", "default-type")
		assert.Equal(t, "default-type", linkType)
		assert.Equal(t, "foo/bar", link)
	})

	t.Run("empty link returns preferred type unchanged", func(t *testing.T) {
		linkType, link := ParseRenderedLink("", "default-type")
		assert.Equal(t, "default-type", linkType)
		assert.Empty(t, link)
	})

	t.Run("prefix with slash extracts type and remainder", func(t *testing.T) {
		// "/:foo/bar" splits the "/:foo" prefix and returns "bar" as the link.
		linkType, link := ParseRenderedLink("/:foo/bar", "default-type")
		assert.Equal(t, "/:foo", linkType)
		assert.Equal(t, "bar", link)
	})

	t.Run("prefix without trailing content returns empty link", func(t *testing.T) {
		// "/:foo" with no remaining path produces an empty link.
		linkType, link := ParseRenderedLink("/:foo", "default-type")
		assert.Equal(t, "/:foo", linkType)
		assert.Empty(t, link)
	})

	t.Run("prefix followed by single segment", func(t *testing.T) {
		// "/:type/x" -> type="/:type", link="x"
		linkType, link := ParseRenderedLink("/:type/x", "default-type")
		assert.Equal(t, "/:type", linkType)
		assert.Equal(t, "x", link)
	})

	t.Run("deeply nested link", func(t *testing.T) {
		// The split uses the first slash after position 1, so deeply nested
		// content is preserved in the link part.
		linkType, link := ParseRenderedLink("/:img/path/to/file.png", "default-type")
		assert.Equal(t, "/:img", linkType)
		assert.Equal(t, "path/to/file.png", link)
	})
}
