// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package reqctx

import (
	"context"
	"io"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewRequestContextForTest(t *testing.T) {
	parent := context.WithValue(context.Background(), "parentKey", "parentVal")
	rc := NewRequestContextForTest(parent)

	assert.NotNil(t, rc)
	assert.Equal(t, "parentVal", rc.Value("parentKey"))

	// RequestDataStoreKey always returns the underlying store
	storeVal := rc.GetContextValue(RequestDataStoreKey)
	assert.NotNil(t, storeVal)
}

func TestRequestContext_GetSetContextValue(t *testing.T) {
	rc := NewRequestContextForTest(context.Background())

	// Initially empty
	assert.Nil(t, rc.GetContextValue("missing"))

	// Set and get
	rc.SetContextValue("k", "v")
	assert.Equal(t, "v", rc.GetContextValue("k"))

	// Overwrite
	rc.SetContextValue("k", 42)
	assert.Equal(t, 42, rc.GetContextValue("k"))

	// Nil value still overwrites — this matches map semantics
	rc.SetContextValue("k", nil)
	assert.Nil(t, rc.GetContextValue("k"))
}

func TestRequestContext_Value_Chain(t *testing.T) {
	parent := context.WithValue(context.Background(), "fromParent", 1)
	rc := NewRequestContextForTest(parent)

	// Key only in parent context
	assert.Equal(t, 1, rc.Value("fromParent"))

	// Key overridden by request context store
	rc.SetContextValue("fromParent", 2)
	assert.Equal(t, 2, rc.Value("fromParent"))

	// Key only in request context store
	rc.SetContextValue("storeOnly", "yes")
	assert.Equal(t, "yes", rc.Value("storeOnly"))
}

func TestRequestContext_GetData_LazyInit(t *testing.T) {
	rc := NewRequestContextForTest(context.Background())

	data := rc.GetData()
	assert.NotNil(t, data)

	// Mutations are observable from the returned map
	data["hello"] = "world"
	assert.Equal(t, "world", rc.GetData()["hello"])
}

func TestContextData_MergeFrom(t *testing.T) {
	target := ContextData{"a": 1, "b": 2}
	source := ContextData{"b": 20, "c": 3}

	result := target.MergeFrom(source)

	// Original key overwritten
	assert.Equal(t, 20, result["b"])
	// New key added
	assert.Equal(t, 3, result["c"])
	// Unaffected key preserved
	assert.Equal(t, 1, result["a"])

	// MergeFrom returns the same map — mutations via result visible on target
	result["x"] = 99
	assert.Equal(t, 99, target["x"])
}

type fakeCloser struct {
	mu     sync.Mutex
	closed bool
}

func (f *fakeCloser) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func (f *fakeCloser) IsClosed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}

func TestRequestContext_CleanUpRegistration(t *testing.T) {
	rc := NewRequestContextForTest(context.Background())

	store := GetRequestDataStore(rc)
	assert.NotNil(t, store)

	// AddCleanUp and AddCloser should not panic during registration
	rc.AddCleanUp(func() {})
	rc.AddCleanUp(func() {})

	c := &fakeCloser{}
	rc.AddCloser(c)

	// Close was not invoked
	assert.False(t, c.IsClosed())
}

func TestRequestContext_ConcurrentAccess(t *testing.T) {
	rc := NewRequestContextForTest(context.Background())

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func(id int) {
			defer wg.Done()
			key := id
			rc.SetContextValue(key, id*2)
		}(i)
		go func(id int) {
			defer wg.Done()
			// Read concurrently with writes
			_ = rc.GetContextValue(id)
		}(i)
	}
	wg.Wait()

	// All writes visible
	for i := 0; i < 50; i++ {
		assert.Equal(t, i*2, rc.GetContextValue(i))
	}
}

func TestFromContext_WithRequestContext(t *testing.T) {
	rc := NewRequestContextForTest(context.Background())
	result := FromContext(rc)
	assert.Equal(t, rc, result)
}

func TestFromContext_WithStoreFromValue(t *testing.T) {
	rc := NewRequestContextForTest(context.Background())
	store := GetRequestDataStore(rc)
	assert.NotNil(t, store)

	// Plain context without the store value returns nil
	assert.Nil(t, FromContext(context.Background()))
	assert.Nil(t, GetRequestDataStore(context.Background()))
}

func TestRequestDataStoreInterface(t *testing.T) {
	rc := NewRequestContextForTest(context.Background())
	var _ RequestDataStore = rc

	rc.SetContextValue("key", "val")
	assert.Equal(t, "val", rc.GetContextValue("key"))

	data := rc.GetData()
	data["d"] = 1
	assert.Equal(t, 1, rc.GetData()["d"])

	rc.AddCleanUp(func() {})
	rc.AddCloser(&fakeCloser{})
}

func TestContextDataProvider(t *testing.T) {
	cd := ContextData{"x": 1}
	var _ ContextDataProvider = cd

	got := cd.GetData()
	assert.Equal(t, 1, got["x"])
	// GetData returns the same underlying map
	got["y"] = 2
	assert.Equal(t, 2, cd["y"])
}

var _ io.Closer = (*fakeCloser)(nil)
