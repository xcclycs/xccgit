// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package migration

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockDownloader struct {
	callCount atomic.Int32
	err       error
	repoInfo  *Repository
	topics    []string
}

func (m *mockDownloader) GetRepoInfo(_ context.Context) (*Repository, error) {
	m.callCount.Add(1)
	if m.err != nil && m.callCount.Load() < 3 {
		return nil, m.err
	}
	return m.repoInfo, m.err
}

func (m *mockDownloader) GetTopics(_ context.Context) ([]string, error) {
	m.callCount.Add(1)
	if m.err != nil && m.callCount.Load() < 3 {
		return nil, m.err
	}
	return m.topics, m.err
}

func (m *mockDownloader) GetMilestones(_ context.Context) ([]*Milestone, error) {
	return nil, ErrNotSupported{Entity: "Milestones"}
}

func (m *mockDownloader) GetReleases(_ context.Context) ([]*Release, error) {
	return nil, ErrNotSupported{Entity: "Releases"}
}

func (m *mockDownloader) GetLabels(_ context.Context) ([]*Label, error) {
	return nil, ErrNotSupported{Entity: "Labels"}
}

func (m *mockDownloader) GetIssues(_ context.Context, page, perPage int) ([]*Issue, bool, error) {
	return nil, false, ErrNotSupported{Entity: "Issues"}
}

func (m *mockDownloader) GetComments(_ context.Context, commentable Commentable) ([]*Comment, bool, error) {
	return nil, false, ErrNotSupported{Entity: "Comments"}
}

func (m *mockDownloader) GetAllComments(_ context.Context, page, perPage int) ([]*Comment, bool, error) {
	return nil, false, ErrNotSupported{Entity: "AllComments"}
}

func (m *mockDownloader) GetPullRequests(_ context.Context, page, perPage int) ([]*PullRequest, bool, error) {
	return nil, false, ErrNotSupported{Entity: "PullRequests"}
}

func (m *mockDownloader) GetReviews(_ context.Context, reviewable Reviewable) ([]*Review, error) {
	return nil, ErrNotSupported{Entity: "Reviews"}
}

func (m *mockDownloader) FormatCloneURL(opts MigrateOptions, remoteAddr string) (string, error) {
	return remoteAddr, nil
}

func (m *mockDownloader) SupportGetRepoComments() bool {
	return false
}

func TestRetryDownloader_SuccessOnFirstTry(t *testing.T) {
	mock := &mockDownloader{
		repoInfo: &Repository{Name: "test-repo"},
		err:      nil,
	}
	d := NewRetryDownloader(mock, 3, 0)

	repo, err := d.GetRepoInfo(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "test-repo", repo.Name)
	assert.Equal(t, int32(1), mock.callCount.Load())
}

func TestRetryDownloader_RetriesOnFailure(t *testing.T) {
	mock := &mockDownloader{
		repoInfo: &Repository{Name: "test-repo"},
		err:      errors.New("temporary failure"),
	}
	d := NewRetryDownloader(mock, 3, 0)

	_, err := d.GetRepoInfo(context.Background())
	// After 3 tries, still fails because err is always returned until callCount >= 3
	// The mock returns err even when callCount >= 3, so this should fail
	require.Error(t, err)
	assert.Equal(t, "temporary failure", err.Error())
}

func TestRetryDownloader_ErrNotSupportedNoRetry(t *testing.T) {
	mock := &mockDownloader{
		err: ErrNotSupported{Entity: "RepoInfo"},
	}
	d := NewRetryDownloader(mock, 3, 0)

	_, err := d.GetRepoInfo(context.Background())
	require.Error(t, err)
	assert.True(t, IsErrNotSupported(err))
	// Should only be called once since ErrNotSupported skips retry
	assert.Equal(t, int32(1), mock.callCount.Load())
}

func TestRetryDownloader_ContextCancellation(t *testing.T) {
	mock := &mockDownloader{
		err: errors.New("always fail"),
	}
	d := NewRetryDownloader(mock, 10, 0)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := d.GetRepoInfo(ctx)
	require.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

func TestRetryDownloader_TopicsSuccessOnFirstTry(t *testing.T) {
	mock := &mockDownloader{
		topics: []string{"go", "git"},
		err:    nil,
	}
	d := NewRetryDownloader(mock, 3, 0)

	topics, err := d.GetTopics(context.Background())
	require.NoError(t, err)
	assert.Equal(t, []string{"go", "git"}, topics)
}

func TestRetryDownloader_NullDownloaderErrNotSupported(t *testing.T) {
	d := NewRetryDownloader(NullDownloader{}, 3, 0)

	_, err := d.GetRepoInfo(context.Background())
	require.Error(t, err)
	assert.True(t, IsErrNotSupported(err))

	_, err = d.GetTopics(context.Background())
	require.Error(t, err)
	assert.True(t, IsErrNotSupported(err))
}
