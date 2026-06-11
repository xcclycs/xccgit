// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package webhook

import (
	"testing"

	api "gitea.dev/modules/structs"
	webhook_module "gitea.dev/modules/webhook"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWechatworkPayload(t *testing.T) {
	wc := wechatworkConvertor{}

	t.Run("Create", func(t *testing.T) {
		p := createTestPayload()

		pl, err := wc.Create(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "[test/repo] branch test created")
	})

	t.Run("Delete", func(t *testing.T) {
		p := deleteTestPayload()

		pl, err := wc.Delete(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "[test/repo] branch test deleted")
	})

	t.Run("Fork", func(t *testing.T) {
		p := forkTestPayload()

		pl, err := wc.Fork(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "test/repo2 is forked to test/repo")
	})

	t.Run("Push", func(t *testing.T) {
		p := pushTestPayload()

		pl, err := wc.Push(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "test/repo:test")
	})

	t.Run("Issue", func(t *testing.T) {
		p := issueTestPayload()

		p.Action = api.HookIssueOpened
		pl, err := wc.Issue(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "Issue")
	})

	t.Run("IssueComment", func(t *testing.T) {
		p := issueCommentTestPayload()

		pl, err := wc.IssueComment(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "more info needed")
	})

	t.Run("PullRequest", func(t *testing.T) {
		p := pullRequestTestPayload()

		pl, err := wc.PullRequest(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "Fix bug")
	})

	t.Run("Review", func(t *testing.T) {
		p := pullRequestTestPayload()
		p.Action = api.HookIssueReviewed

		pl, err := wc.Review(p, webhook_module.HookEventPullRequestReviewApproved)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "approved")
	})

	t.Run("Repository", func(t *testing.T) {
		p := repositoryTestPayload()

		pl, err := wc.Repository(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "Repository created")
	})

	t.Run("Wiki", func(t *testing.T) {
		p := wikiTestPayload()

		p.Action = api.HookWikiCreated
		pl, err := wc.Wiki(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "index")
	})

	t.Run("Release", func(t *testing.T) {
		p := pullReleaseTestPayload()

		pl, err := wc.Release(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "v1.0")
	})

	t.Run("Package", func(t *testing.T) {
		p := packageTestPayload()

		pl, err := wc.Package(p)
		require.NoError(t, err)

		assert.Equal(t, "markdown", pl.Msgtype)
		assert.Contains(t, pl.Markdown.Content, "GiteaContainer")
	})
}