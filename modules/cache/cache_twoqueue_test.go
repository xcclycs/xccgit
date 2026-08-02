// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cache

import (
	"testing"
	"time"

	mc "gitea.com/go-chi/cache" //nolint:depguard // we wrap this package here

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTwoQueueCache(t *testing.T) *TwoQueueCache {
	t.Helper()
	c := &TwoQueueCache{}
	err := c.StartAndGC(mc.Options{
		Adapter:       "twoqueue",
		AdapterConfig: "100",
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = c.Flush() })
	return c
}

func TestTwoQueueCache_PutGet(t *testing.T) {
	c := newTwoQueueCache(t)

	// key not exist returns nil
	assert.Nil(t, c.Get("nonexist"))

	// put and get
	assert.NoError(t, c.Put("key1", "value1", 0))
	assert.Equal(t, "value1", c.Get("key1"))

	// overwrite
	assert.NoError(t, c.Put("key1", "value2", 0))
	assert.Equal(t, "value2", c.Get("key1"))
}

func TestTwoQueueCache_Delete(t *testing.T) {
	c := newTwoQueueCache(t)

	assert.NoError(t, c.Put("key1", "value1", 0))
	assert.Equal(t, "value1", c.Get("key1"))

	assert.NoError(t, c.Delete("key1"))
	assert.Nil(t, c.Get("key1"))

	// delete non-existent key is no-op
	assert.NoError(t, c.Delete("nonexist"))
}

func TestTwoQueueCache_IsExist(t *testing.T) {
	c := newTwoQueueCache(t)

	assert.False(t, c.IsExist("key1"))

	assert.NoError(t, c.Put("key1", "value1", 0))
	assert.True(t, c.IsExist("key1"))

	assert.NoError(t, c.Delete("key1"))
	assert.False(t, c.IsExist("key1"))
}

func TestTwoQueueCache_IncrDecr(t *testing.T) {
	c := newTwoQueueCache(t)

	// incr on non-existent key is no-op (returns nil)
	assert.NoError(t, c.Incr("counter"))

	// incr on existing int
	assert.NoError(t, c.Put("counter", int64(1), 0))
	assert.NoError(t, c.Incr("counter"))
	assert.Equal(t, int64(2), c.Get("counter"))

	// decr
	assert.NoError(t, c.Decr("counter"))
	assert.Equal(t, int64(1), c.Get("counter"))

	// decr on non-existent key is no-op
	assert.NoError(t, c.Decr("nonexist"))
}

func TestTwoQueueCache_Flush(t *testing.T) {
	c := newTwoQueueCache(t)

	assert.NoError(t, c.Put("key1", "value1", 0))
	assert.NoError(t, c.Put("key2", "value2", 0))

	assert.NoError(t, c.Flush())

	assert.Nil(t, c.Get("key1"))
	assert.Nil(t, c.Get("key2"))
	assert.False(t, c.IsExist("key1"))
}

func TestTwoQueueCache_Expiry(t *testing.T) {
	c := newTwoQueueCache(t)

	// timeout=1 means expire after 1 second
	assert.NoError(t, c.Put("ephemeral", "data", 1))
	assert.Equal(t, "data", c.Get("ephemeral"))
	assert.True(t, c.IsExist("ephemeral"))

	// wait for expiry
	time.Sleep(1100 * time.Millisecond)

	assert.Nil(t, c.Get("ephemeral"))
	assert.False(t, c.IsExist("ephemeral"))
}

func TestTwoQueueCache_StartAndGC_InvalidConfig(t *testing.T) {
	c := &TwoQueueCache{}
	err := c.StartAndGC(mc.Options{
		Adapter:       "twoqueue",
		AdapterConfig: "not-a-number",
	})
	// not-a-number is not valid JSON either, so should error
	assert.Error(t, err)
}

func TestTwoQueueCache_StartAndGC_JSONConfig(t *testing.T) {
	c := &TwoQueueCache{}
	err := c.StartAndGC(mc.Options{
		Adapter:       "twoqueue",
		AdapterConfig: `{"size":50,"recent_ratio":0.3,"ghost_ratio":0.1}`,
	})
	require.NoError(t, err)

	assert.NoError(t, c.Put("k", "v", 0))
	assert.Equal(t, "v", c.Get("k"))
}

func TestTwoQueueCache_Ping(t *testing.T) {
	c := newTwoQueueCache(t)
	assert.NoError(t, c.Ping())
}

func TestTwoQueueCache_IncrExpiredKey(t *testing.T) {
	c := newTwoQueueCache(t)

	assert.NoError(t, c.Put("counter", int64(1), 1))
	time.Sleep(1100 * time.Millisecond)

	// incr on expired key should be no-op
	assert.NoError(t, c.Incr("counter"))
	assert.Nil(t, c.Get("counter"))
}

func TestTwoQueueCache_DecrExpiredKey(t *testing.T) {
	c := newTwoQueueCache(t)

	assert.NoError(t, c.Put("counter", int64(1), 1))
	time.Sleep(1100 * time.Millisecond)

	// decr on expired key should be no-op
	assert.NoError(t, c.Decr("counter"))
	assert.Nil(t, c.Get("counter"))
}

func TestMemoryItem_HasExpired(t *testing.T) {
	item := &MemoryItem{Val: "data", Created: time.Now().Unix(), Timeout: 0}
	assert.False(t, item.hasExpired())

	item = &MemoryItem{Val: "data", Created: time.Now().Unix(), Timeout: 60}
	assert.False(t, item.hasExpired())

	item = &MemoryItem{Val: "data", Created: time.Now().Unix() - 61, Timeout: 60}
	assert.True(t, item.hasExpired())
}
