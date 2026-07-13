// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package context

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"gitea.dev/modules/setting"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetQueryBeforeSince(t *testing.T) {
	setting.IsInTesting = true

	parse := func(values url.Values) (before, since int64, err error) {
		req := httptest.NewRequest(http.MethodGet, "/?"+values.Encode(), nil)
		resp := httptest.NewRecorder()
		base := NewBaseContextForTest(resp, req)
		return GetQueryBeforeSince(base)
	}

	t.Run("Empty", func(t *testing.T) {
		before, since, err := parse(url.Values{})
		require.NoError(t, err)
		assert.Zero(t, before)
		assert.Zero(t, since)
	})

	t.Run("ValidBeforeAndSince", func(t *testing.T) {
		beforeTS := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		sinceTS := time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)
		before, since, err := parse(url.Values{
			"before": []string{beforeTS.Format(time.RFC3339)},
			"since":  []string{sinceTS.Format(time.RFC3339)},
		})
		require.NoError(t, err)
		assert.Equal(t, beforeTS.Unix(), before)
		assert.Equal(t, sinceTS.Unix(), since)
	})

	t.Run("InvalidBefore", func(t *testing.T) {
		_, _, err := parse(url.Values{
			"before": []string{"not-a-date"},
			"since":  []string{"2025-01-01T00:00:00Z"},
		})
		require.Error(t, err)
	})

	t.Run("InvalidSince", func(t *testing.T) {
		_, _, err := parse(url.Values{
			"before": []string{"2025-01-01T00:00:00Z"},
			"since":  []string{"not-a-date"},
		})
		require.Error(t, err)
	})

	t.Run("WhitespaceTrimmed", func(t *testing.T) {
		before, since, err := parse(url.Values{
			"before": []string{"  "},
			"since":  []string{"  "},
		})
		require.NoError(t, err)
		assert.Zero(t, before)
		assert.Zero(t, since)
	})

	t.Run("ZeroTimeIgnored", func(t *testing.T) {
		before, since, err := parse(url.Values{
			"before": []string{"0001-01-01T00:00:00Z"},
		})
		require.NoError(t, err)
		assert.Zero(t, before)
		assert.Zero(t, since)
	})
}
