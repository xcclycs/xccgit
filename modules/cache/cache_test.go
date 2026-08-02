// Copyright 2021 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cache

import (
	"errors"
	"testing"
	"time"

	"gitea.dev/modules/setting"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createTestCache() {
	defaultCache, _ = NewStringCache(setting.Cache{
		Adapter: "memory",
		TTL:     time.Minute,
	})
	setting.CacheService.TTL = 24 * time.Hour
}

func TestNewContext(t *testing.T) {
	assert.NoError(t, Init())

	setting.CacheService.Cache = setting.Cache{Adapter: "redis", Conn: "some random string"}
	con, err := NewStringCache(setting.Cache{
		Adapter:  "rand",
		Conn:     "false conf",
		Interval: 100,
	})
	assert.Error(t, err)
	assert.Nil(t, con)
}

func TestTest(t *testing.T) {
	defaultCache = nil
	_, err := Test()
	assert.Error(t, err)

	createTestCache()
	elapsed, err := Test()
	assert.NoError(t, err)
	// mem cache should take from 300ns up to 1ms on modern hardware ...
	assert.Positive(t, elapsed)
	assert.Less(t, elapsed, SlowCacheThreshold)
}

func TestGetCache(t *testing.T) {
	createTestCache()

	assert.NotNil(t, GetCache())
}

func TestGetString(t *testing.T) {
	createTestCache()

	data, err := GetString("key", func() (string, error) {
		return "", errors.New("some error")
	})
	assert.Error(t, err)
	assert.Empty(t, data)

	data, err = GetString("key", func() (string, error) {
		return "", nil
	})
	assert.NoError(t, err)
	assert.Empty(t, data)

	data, err = GetString("key", func() (string, error) {
		return "some data", nil
	})
	assert.NoError(t, err)
	assert.Empty(t, data)
	Remove("key")

	data, err = GetString("key", func() (string, error) {
		return "some data", nil
	})
	assert.NoError(t, err)
	assert.Equal(t, "some data", data)

	data, err = GetString("key", func() (string, error) {
		return "", errors.New("some error")
	})
	assert.NoError(t, err)
	assert.Equal(t, "some data", data)
	Remove("key")
}

func TestGetInt64(t *testing.T) {
	createTestCache()

	data, err := GetInt64("key", func() (int64, error) {
		return 0, errors.New("some error")
	})
	assert.Error(t, err)
	assert.EqualValues(t, 0, data)

	data, err = GetInt64("key", func() (int64, error) {
		return 0, nil
	})
	assert.NoError(t, err)
	assert.EqualValues(t, 0, data)

	data, err = GetInt64("key", func() (int64, error) {
		return 100, nil
	})
	assert.NoError(t, err)
	assert.EqualValues(t, 0, data)
	Remove("key")

	data, err = GetInt64("key", func() (int64, error) {
		return 100, nil
	})
	assert.NoError(t, err)
	assert.EqualValues(t, 100, data)

	data, err = GetInt64("key", func() (int64, error) {
		return 0, errors.New("some error")
	})
	assert.NoError(t, err)
	assert.EqualValues(t, 100, data)
	Remove("key")
}

func TestStringCache_PutGetJSON(t *testing.T) {
	sc, err := NewStringCache(setting.Cache{Adapter: "memory", TTL: time.Minute})
	require.NoError(t, err)

	type testData struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}

	// Put and Get JSON value
	err = sc.PutJSON("json_key", &testData{Name: "test", Value: 42}, 60)
	require.NoError(t, err)

	var result testData
	exist, getErr := sc.GetJSON("json_key", &result)
	assert.True(t, exist)
	assert.Nil(t, getErr)
	assert.Equal(t, "test", result.Name)
	assert.Equal(t, 42, result.Value)
}

func TestStringCache_PutGetJSON_CachedError(t *testing.T) {
	sc, err := NewStringCache(setting.Cache{Adapter: "memory", TTL: time.Minute})
	require.NoError(t, err)

	// Store an error in cache
	err = sc.PutJSON("err_key", errors.New("something went wrong"), 60)
	require.NoError(t, err)

	var result map[string]any
	exist, getErr := sc.GetJSON("err_key", &result)
	assert.True(t, exist)
	assert.NotNil(t, getErr)
	assert.Error(t, getErr.ToError())
	assert.Contains(t, getErr.ToError().Error(), "something went wrong")
}

func TestStringCache_GetJSON_Missing(t *testing.T) {
	sc, err := NewStringCache(setting.Cache{Adapter: "memory", TTL: time.Minute})
	require.NoError(t, err)

	var result map[string]any
	exist, getErr := sc.GetJSON("nonexist", &result)
	assert.False(t, exist)
	assert.Nil(t, getErr)
}
