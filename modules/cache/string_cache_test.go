// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cache

import (
	"errors"
	"testing"

	"gitea.dev/modules/setting"
	"github.com/stretchr/testify/assert"
)

func TestStringCache_GetPut(t *testing.T) {
	cache, err := NewStringCache(setting.Cache{Adapter: "memory"})
	assert.NoError(t, err)
	assert.NotNil(t, cache)

	testCases := []struct {
		name     string
		key      string
		value    string
		expected string
	}{
		{"simple string", "key1", "value1", "value1"},
		{"empty string", "key2", "", ""},
		{"special chars", "key3", "test@#$%", "test@#$%"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := cache.Put(tc.key, tc.value, 60)
			assert.NoError(t, err)

			val, ok := cache.Get(tc.key)
			assert.True(t, ok)
			assert.Equal(t, tc.expected, val)
		})
	}
}

func TestStringCache_GetNotFound(t *testing.T) {
	cache, err := NewStringCache(setting.Cache{Adapter: "memory"})
	assert.NoError(t, err)

	val, ok := cache.Get("nonexistent")
	assert.False(t, ok)
	assert.Empty(t, val)
}

func TestStringCache_Delete(t *testing.T) {
	cache, err := NewStringCache(setting.Cache{Adapter: "memory"})
	assert.NoError(t, err)

	err = cache.Put("key", "value", 60)
	assert.NoError(t, err)

	err = cache.Delete("key")
	assert.NoError(t, err)

	val, ok := cache.Get("key")
	assert.False(t, ok)
	assert.Empty(t, val)
}

func TestStringCache_IsExist(t *testing.T) {
	cache, err := NewStringCache(setting.Cache{Adapter: "memory"})
	assert.NoError(t, err)

	assert.False(t, cache.IsExist("nonexistent"))

	err = cache.Put("existing", "value", 60)
	assert.NoError(t, err)

	assert.True(t, cache.IsExist("existing"))
}

func TestStringCache_PutJSON_GetJSON(t *testing.T) {
	cache, err := NewStringCache(setting.Cache{Adapter: "memory"})
	assert.NoError(t, err)

	type testStruct struct {
		Name  string
		Age   int
		Score float64
	}

	t.Run("struct serialization", func(t *testing.T) {
		data := testStruct{Name: "test", Age: 20, Score: 95.5}
		err := cache.PutJSON("struct_key", data, 60)
		assert.NoError(t, err)

		var result testStruct
		exist, getErr := cache.GetJSON("struct_key", &result)
		assert.True(t, exist)
		assert.Nil(t, getErr)
		assert.Equal(t, data, result)
	})

	t.Run("primitive types", func(t *testing.T) {
		err := cache.PutJSON("int_key", 42, 60)
		assert.NoError(t, err)

		var result int
		exist, getErr := cache.GetJSON("int_key", &result)
		assert.True(t, exist)
		assert.Nil(t, getErr)
		assert.Equal(t, 42, result)
	})

	t.Run("string type", func(t *testing.T) {
		err := cache.PutJSON("str_key", "hello", 60)
		assert.NoError(t, err)

		var result string
		exist, getErr := cache.GetJSON("str_key", &result)
		assert.True(t, exist)
		assert.Nil(t, getErr)
		assert.Equal(t, "hello", result)
	})
}

func TestStringCache_PutJSON_Error(t *testing.T) {
	cache, err := NewStringCache(setting.Cache{Adapter: "memory"})
	assert.NoError(t, err)

	testErr := errors.New("test error message")
	err = cache.PutJSON("error_key", testErr, 60)
	assert.NoError(t, err)

	var result string
	exist, getErr := cache.GetJSON("error_key", &result)
	assert.True(t, exist)
	assert.NotNil(t, getErr)
	assert.Contains(t, getErr.ToError().Error(), "test error message")
}

func TestStringCache_GetJSON_NotFound(t *testing.T) {
	cache, err := NewStringCache(setting.Cache{Adapter: "memory"})
	assert.NoError(t, err)

	var result string
	exist, getErr := cache.GetJSON("nonexistent", &result)
	assert.False(t, exist)
	assert.Nil(t, getErr)
}

func TestStringCache_GetJSON_InvalidJSON(t *testing.T) {
	cache, err := NewStringCache(setting.Cache{Adapter: "memory"})
	assert.NoError(t, err)

	err = cache.Put("invalid_json", "not valid json", 60)
	assert.NoError(t, err)

	var result map[string]any
	exist, getErr := cache.GetJSON("invalid_json", &result)
	assert.False(t, exist)
	assert.NotNil(t, getErr)
}

func TestStringCache_Ping(t *testing.T) {
	cache, err := NewStringCache(setting.Cache{Adapter: "memory"})
	assert.NoError(t, err)

	err = cache.Ping()
	assert.NoError(t, err)
}

func TestStringCache_ChiCache(t *testing.T) {
	cache, err := NewStringCache(setting.Cache{Adapter: "memory"})
	assert.NoError(t, err)

	chiCache := cache.ChiCache()
	assert.NotNil(t, chiCache)
}