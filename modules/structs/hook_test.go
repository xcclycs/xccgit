// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package structs

import (
	"testing"

	"gitea.dev/modules/json"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseCreateHook_Valid(t *testing.T) {
	raw := []byte(`{
		"sha": "abc123",
		"ref": "main",
		"ref_type": "branch",
		"repository": {"id": 1, "name": "test"},
		"sender": {"id": 2, "login": "user"}
	}`)
	hook, err := ParseCreateHook(raw)
	require.NoError(t, err)
	assert.Equal(t, "abc123", hook.Sha)
	assert.Equal(t, "main", hook.Ref)
	assert.Equal(t, "branch", hook.RefType)
	assert.NotNil(t, hook.Repo)
	assert.NotNil(t, hook.Sender)
}

func TestParseCreateHook_MissingRepo(t *testing.T) {
	raw := []byte(`{"sha": "abc123", "ref": "main", "ref_type": "branch"}`)
	hook, err := ParseCreateHook(raw)
	assert.Nil(t, hook)
	assert.Equal(t, ErrInvalidReceiveHook, err)
}

func TestParseCreateHook_MissingRef(t *testing.T) {
	raw := []byte(`{"sha": "abc123", "ref_type": "branch", "repository": {"id": 1}}`)
	hook, err := ParseCreateHook(raw)
	assert.Nil(t, hook)
	assert.Equal(t, ErrInvalidReceiveHook, err)
}

func TestParseCreateHook_InvalidJSON(t *testing.T) {
	raw := []byte(`{invalid}`)
	hook, err := ParseCreateHook(raw)
	assert.Nil(t, hook)
	assert.Error(t, err)
}

func TestParsePushHook_Valid(t *testing.T) {
	raw := []byte(`{
		"ref": "refs/heads/main",
		"before": "abc",
		"after": "def",
		"repository": {"id": 1, "name": "test"},
		"pusher": {"login": "user"},
		"sender": {"id": 2, "login": "user"}
	}`)
	hook, err := ParsePushHook(raw)
	require.NoError(t, err)
	assert.Equal(t, "refs/heads/main", hook.Ref)
	assert.Equal(t, "abc", hook.Before)
	assert.Equal(t, "def", hook.After)
	assert.NotNil(t, hook.Repo)
}

func TestParsePushHook_MissingRepo(t *testing.T) {
	raw := []byte(`{"ref": "refs/heads/main", "before": "abc", "after": "def"}`)
	hook, err := ParsePushHook(raw)
	assert.Nil(t, hook)
	assert.Equal(t, ErrInvalidReceiveHook, err)
}

func TestParsePushHook_MissingRef(t *testing.T) {
	raw := []byte(`{"before": "abc", "after": "def", "repository": {"id": 1}}`)
	hook, err := ParsePushHook(raw)
	assert.Nil(t, hook)
	assert.Equal(t, ErrInvalidReceiveHook, err)
}

func TestParsePushHook_InvalidJSON(t *testing.T) {
	raw := []byte(`not-json`)
	hook, err := ParsePushHook(raw)
	assert.Nil(t, hook)
	assert.Error(t, err)
}

func TestPushPayload_Branch(t *testing.T) {
	p := &PushPayload{Ref: "refs/heads/feature-branch"}
	assert.Equal(t, "feature-branch", p.Branch())

	p = &PushPayload{Ref: "feature-branch"}
	assert.Equal(t, "feature-branch", p.Branch())

	p = &PushPayload{Ref: "refs/tags/v1.0"}
	assert.Equal(t, "refs/tags/v1.0", p.Branch())
}

func TestPullRequestPayloadSynchronizeBeforeAfter(t *testing.T) {
	payload := &PullRequestPayload{
		Action: HookIssueSynchronized,
		Before: "1111111111111111111111111111111111111111",
		After:  "2222222222222222222222222222222222222222",
		Index:  12,
	}

	data, err := json.Marshal(payload)
	require.NoError(t, err)

	assert.JSONEq(t, `{
		"action": "synchronized",
		"before": "1111111111111111111111111111111111111111",
		"after": "2222222222222222222222222222222222222222",
		"number": 12,
		"commit_id": "",
		"pull_request": null,
		"repository": null,
		"requested_reviewer": null,
		"review": null,
		"sender": null
	}`, string(data))
}

func TestPullRequestPayloadNonSynchronizeOmitsBeforeAfter(t *testing.T) {
	payload := &PullRequestPayload{
		Action: HookIssueOpened,
		Index:  12,
	}

	data, err := json.Marshal(payload)
	require.NoError(t, err)

	assert.JSONEq(t, `{
		"action": "opened",
		"number": 12,
		"commit_id": "",
		"pull_request": null,
		"repository": null,
		"requested_reviewer": null,
		"review": null,
		"sender": null
	}`, string(data))
}
