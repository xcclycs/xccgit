// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cache

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestEphemeralCache_GetPut(t *testing.T) {
	cache := NewEphemeralCache()

	testCases := []struct {
		name     string
		tp       any
		key      any
		value    any
		expected any
	}{
		{"string key value", "type1", "key1", "value1", "value1"},
		{"int key value", "type2", 42, 100, 100},
		{"nil value", "type3", "key3", nil, nil},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cache.Put(tc.tp, tc.key, tc.value)

			val, ok := cache.Get(tc.tp, tc.key)
			assert.True(t, ok)
			assert.Equal(t, tc.expected, val)
		})
	}
}

func TestEphemeralCache_GetNotFound(t *testing.T) {
	cache := NewEphemeralCache()

	val, ok := cache.Get("type", "nonexistent")
	assert.False(t, ok)
	assert.Nil(t, val)
}

func TestEphemeralCache_Delete(t *testing.T) {
	cache := NewEphemeralCache()

	cache.Put("type", "key", "value")

	val, ok := cache.Get("type", "key")
	assert.True(t, ok)
	assert.Equal(t, "value", val)

	cache.Delete("type", "key")

	val, ok = cache.Get("type", "key")
	assert.False(t, ok)
	assert.Nil(t, val)
}

func TestEphemeralCache_MultipleTypes(t *testing.T) {
	cache := NewEphemeralCache()

	cache.Put("users", "id1", "user1")
	cache.Put("repos", "id1", "repo1")

	val1, ok1 := cache.Get("users", "id1")
	assert.True(t, ok1)
	assert.Equal(t, "user1", val1)

	val2, ok2 := cache.Get("repos", "id1")
	assert.True(t, ok2)
	assert.Equal(t, "repo1", val2)
}

func TestEphemeralCache_ConcurrentAccess(t *testing.T) {
	cache := NewEphemeralCache()
	var wg sync.WaitGroup
	iterations := 100

	wg.Add(iterations * 2)
	for i := 0; i < iterations; i++ {
		go func(id int) {
			defer wg.Done()
			cache.Put("concurrent", id, id*2)
		}(i)

		go func(id int) {
			defer wg.Done()
			val, ok := cache.Get("concurrent", id)
			if ok {
				assert.Equal(t, id*2, val)
			}
		}(i)
	}

	wg.Wait()
}

func TestEphemeralCache_LifetimeCheck(t *testing.T) {
	cache := NewEphemeralCache(time.Nanosecond)
	time.Sleep(time.Millisecond)

	cache.Put("test", "key", "value")

	val, ok := cache.Get("test", "key")
	assert.False(t, ok)
	assert.Nil(t, val)
}

func TestEphemeralCache_DefaultLifetime(t *testing.T) {
	cache := NewEphemeralCache()

	cache.Put("test", "key", "value")

	time.Sleep(time.Millisecond)

	val, ok := cache.Get("test", "key")
	assert.True(t, ok)
	assert.Equal(t, "value", val)
}

func TestGetWithEphemeralCache(t *testing.T) {
	ctx := context.Background()
	cache := NewEphemeralCache()

	counter := 0
	f := func(ctx context.Context, key int) (string, error) {
		counter++
		return "result_" + string(rune('0'+key)), nil
	}

	t.Run("cache miss first call", func(t *testing.T) {
		result, err := GetWithEphemeralCache(ctx, cache, "group", 1, f)
		assert.NoError(t, err)
		assert.Equal(t, "result_1", result)
		assert.Equal(t, 1, counter)
	})

	t.Run("cache hit second call", func(t *testing.T) {
		result, err := GetWithEphemeralCache(ctx, cache, "group", 1, f)
		assert.NoError(t, err)
		assert.Equal(t, "result_1", result)
		assert.Equal(t, 1, counter)
	})

	t.Run("different key triggers new call", func(t *testing.T) {
		result, err := GetWithEphemeralCache(ctx, cache, "group", 2, f)
		assert.NoError(t, err)
		assert.Equal(t, "result_2", result)
		assert.Equal(t, 2, counter)
	})

	t.Run("function error propagates", func(t *testing.T) {
		errorFunc := func(ctx context.Context, key int) (string, error) {
			return "", assert.AnError
		}

		result, err := GetWithEphemeralCache(ctx, cache, "group", 3, errorFunc)
		assert.Error(t, err)
		assert.Empty(t, result)
	})
}