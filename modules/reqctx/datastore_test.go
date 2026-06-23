// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package reqctx

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContextData_MergeFrom(t *testing.T) {
	dst := ContextData{"a": 1, "b": 2}
	src := ContextData{"b": 20, "c": 3}

	dst.MergeFrom(src)
	// dst must be mutated in place; src overrides dst for "b".
	assert.Equal(t, 1, dst["a"])
	assert.Equal(t, 20, dst["b"], "src value must override dst")
	assert.Equal(t, 3, dst["c"])
}

func TestContextData_GetData(t *testing.T) {
	d := ContextData{"k": "v"}
	assert.Equal(t, d, d.GetData())
}

func TestRequestDataStore_GetSetValue(t *testing.T) {
	rc := NewRequestContextForTest(context.Background())

	type k struct{}
	rc.SetContextValue(k{}, "hello")
	assert.Equal(t, "hello", rc.GetContextValue(k{}))

	// Missing key returns nil (per Go's context.Value contract).
	type other struct{}
	assert.Nil(t, rc.GetContextValue(other{}))
}

func TestFromContext_PlainContextWithoutStore(t *testing.T) {
	// A bare context.Context (no data store) must return nil.
	assert.Nil(t, FromContext(context.Background()))
}

func TestFromContext_RequestContext(t *testing.T) {
	// When the ctx already implements RequestContext, FromContext must return
	// it unchanged (no wrapping).
	rc := NewRequestContextForTest(context.Background())
	got := FromContext(rc)
	assert.Same(t, rc, got)
}

func TestFromContext_DerivedContextFindsStore(t *testing.T) {
	// A context derived from a RequestContext (e.g. context.WithValue or
	// context.WithCancel) must still resolve back to the original store.
	// This is the contract used in downstream code that wraps the request
	// context for tracing / cancellation / per-call values.
	rc := NewRequestContextForTest(context.Background())
	type k struct{}
	rc.SetContextValue(k{}, 42)

	// Derive a plain context.WithValue; FromContext must recover the store
	// through the wrapping requestContext.Value dispatch.
	derived := context.WithValue(rc, "derived-key", "v")
	got := FromContext(derived)
	require.NotNil(t, got)
	assert.Equal(t, 42, got.GetContextValue(k{}),
		"value lookups must delegate to the underlying store")
}

func TestGetRequestDataStore_DerivedContext(t *testing.T) {
	// GetRequestDataStore must locate the store through a derived context.
	// The returned store is the inner *requestDataStore, accessible through
	// the RequestContext's GetData/SetContextValue/Value surfaces.
	rc := NewRequestContextForTest(context.Background())
	derived := context.WithValue(rc, "derived-key", "v")
	store := GetRequestDataStore(derived)
	require.NotNil(t, store)
	// Round-trip: write through the resolved store, read back through the
	// original RequestContext.
	type k struct{}
	store.SetContextValue(k{}, "via-store")
	assert.Equal(t, "via-store", rc.GetContextValue(k{}))
}

func TestGetRequestDataStore_NoStore(t *testing.T) {
	// nil for plain context without the store attached.
	assert.Nil(t, GetRequestDataStore(context.Background()))
}

func TestRequestDataStore_GetDataLazy(t *testing.T) {
	// GetData should lazily initialize the map and return the same instance
	// on subsequent calls (callers may mutate it directly).
	rc := NewRequestContextForTest(context.Background())
	d1 := rc.GetData()
	d2 := rc.GetData()
	assert.NotNil(t, d1)
	assert.Len(t, d1, 0)
	// The map is shared: a write through the first reference is observable
	// through the second.
	d1["k"] = "v"
	assert.Equal(t, "v", d2["k"])
}

type errCloser struct{ err error }

func (e errCloser) Close() error { return e.err }

func TestNewRequestContext_RunsCleanUpOnFinish(t *testing.T) {
	// The "real" lifecycle: NewRequestContext returns a finished callback
	// that must invoke cleanUp. Use it to verify that AddCleanUp and
	// AddCloser work via the public API.
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()

	ctx, finished := NewRequestContext(parent, "test-cleanup")
	require.NotNil(t, ctx)

	rc, ok := FromContext(ctx).(RequestContext)
	require.True(t, ok, "ctx must be a RequestContext")

	var calls int
	rc.AddCleanUp(func() { calls++ })
	rc.AddCleanUp(func() { calls += 10 })

	rc.AddCloser(errCloser{err: errors.New("ignored")})

	// Context cancellation must be respected via the underlying stdlib ctx.
	derived, dcancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer dcancel()
	select {
	case <-derived.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("derived context deadline not respected")
	}

	finished()
	assert.Equal(t, 11, calls, "all cleanUp funcs must run exactly once")
}

func TestNewRequestContext_ValuesPersistAcrossDerivation(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()

	ctx, finished := NewRequestContext(parent, "test-persist")
	defer finished()
	rc := FromContext(ctx)
	require.NotNil(t, rc)

	// The store can hold a value that is invisible to context.WithValue.
	// When downstream code derives a new context.Context from this one
	// and looks up the store's key, requestContext.Value must surface it.
	type storeKey struct{}
	rc.SetContextValue(storeKey{}, "from-store")

	type derivedKey struct{}
	derived := context.WithValue(ctx, derivedKey{}, "from-derive")

	assert.Equal(t, "from-store", derived.Value(storeKey{}),
		"store's value must be reachable through a derived context")
	assert.Equal(t, "from-derive", derived.Value(derivedKey{}),
		"derived value must still be reachable through the derived context")
}
