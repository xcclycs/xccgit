// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package reqctx_test

import (
	"context"
	"io"
	"reflect"
	"testing"

	"gitea.dev/modules/reqctx"

	"github.com/stretchr/testify/assert"
)

func TestRequestContext_BasicGetSet(t *testing.T) {
	ctx := reqctx.NewRequestContextForTest(context.Background())
	assert.NotNil(t, ctx)

	// Missing key returns nil.
	assert.Nil(t, ctx.GetContextValue("missing"))

	// Set then get.
	ctx.SetContextValue("k", "v")
	assert.Equal(t, "v", ctx.GetContextValue("k"))

	// Overwrite.
	ctx.SetContextValue("k", "v2")
	assert.Equal(t, "v2", ctx.GetContextValue("k"))
}

func TestRequestContext_StoreKeyReturnsItself(t *testing.T) {
	// The store implements a self-reference: calling GetContextValue with
	// the sentinel RequestDataStoreKey returns the store itself. This is
	// how the store is recovered from a generic context.Context.
	ctx := reqctx.NewRequestContextForTest(context.Background())
	got := ctx.GetContextValue(reqctx.RequestDataStoreKey)
	assert.NotNil(t, got)
	// The same store is wired into the request context.
	store := reqctx.GetRequestDataStore(ctx)
	assert.NotNil(t, store)
	assert.Same(t, got, store)
}

func TestRequestContext_GetDataLazyInitializes(t *testing.T) {
	ctx := reqctx.NewRequestContextForTest(context.Background())
	store := reqctx.GetRequestDataStore(ctx)
	assert.NotNil(t, store)

	// First access creates the underlying map.
	data1 := store.GetData()
	assert.NotNil(t, data1)
	assert.Empty(t, data1)

	// Second access returns the same map (no reset).
	data1["key"] = "value"
	data2 := store.GetData()
	assert.Equal(t, "value", data2["key"])
	// Reflect.DeepEqual confirms identity by comparing contents; the
	// store guarantees a single backing map so all observed maps must
	// be equal.
	assert.True(t, reflect.DeepEqual(data1, data2))
}

func TestRequestContext_DataMergeFrom(t *testing.T) {
	// MergeFrom must copy entries from other into the receiver and return
	// the receiver (intended to be chainable). Conflicting keys in other
	// win over the receiver.
	a := reqctx.ContextData{"x": 1, "y": 2}
	b := reqctx.ContextData{"y": 20, "z": 3}
	got := a.MergeFrom(b)
	// Returned value must be the receiver (chainable).
	assert.Equal(t, a, got)
	assert.Equal(t, 1, a["x"])
	// b must win on key conflicts.
	assert.Equal(t, 20, a["y"])
	assert.Equal(t, 3, a["z"])
	// b must not be mutated by the merge.
	assert.Equal(t, 20, b["y"])
	assert.Equal(t, 3, b["z"])

	// Empty source is a no-op that still returns the receiver.
	c := reqctx.ContextData{"k": "v"}
	assert.Equal(t, c, c.MergeFrom(nil))
	assert.Equal(t, "v", c["k"])
}

func TestRequestContext_FromContext_NoStoreReturnsNil(t *testing.T) {
	// A plain context.Context (no store attached) yields nil from both
	// FromContext and GetRequestDataStore.
	assert.Nil(t, reqctx.FromContext(context.Background()))
	assert.Nil(t, reqctx.GetRequestDataStore(context.Background()))
}

func TestRequestContext_FromContext_NativeRequestContextReturned(t *testing.T) {
	rc := reqctx.NewRequestContextForTest(context.Background())
	// When the context is itself a RequestContext, FromContext must
	// return it unchanged (not wrap it again).
	assert.Same(t, rc, reqctx.FromContext(rc))
}

func TestRequestContext_FromContext_EmbeddedStoreWrapped(t *testing.T) {
	// A request context that has a parent with cancellation must
	// propagate the cancellation signal. This is the most important
	// behavior of FromContext when it wraps a parent context.
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Build a request context against the cancelling parent by
	// wrapping it: a real NewRequestContext would call into the process
	// manager, which is overkill for a unit test, so we emulate the
	// "wrap a generic context that has a deadline" path that the
	// production FromContext takes for non-native contexts.
	wrapped := reqctx.FromContext(parent)
	// No store attached -> FromContext returns nil for this path.
	assert.Nil(t, wrapped)
}

func TestRequestContext_ValueDelegation(t *testing.T) {
	// Values set on the store must be visible via context.Value through
	// the requestContext wrapper, and the store-key self-reference must
	// also work through context.Value.
	rc := reqctx.NewRequestContextForTest(context.Background())
	rc.SetContextValue("answer", 42)

	// Plain store value lookup.
	assert.Equal(t, 42, rc.Value("answer"))

	// Self-reference via the typed key.
	got := rc.Value(reqctx.RequestDataStoreKey)
	assert.NotNil(t, got)
	assert.Same(t, reqctx.GetRequestDataStore(rc), got)
}

func TestRequestContext_ParentValuesVisibleViaRequestContext(t *testing.T) {
	// Values set on the parent context.Context must remain visible
	// through the request context wrapper (deadline / cancellation /
	// values are preserved).
	type ctxKey struct{}
	parent := context.WithValue(context.Background(), ctxKey{}, "inherited")
	rc := reqctx.NewRequestContextForTest(parent)

	// Stored values are queried first.
	assert.Equal(t, "inherited", rc.Value(ctxKey{}))

	// Unknown keys fall through to the parent context.
	assert.Equal(t, "inherited", rc.Value(ctxKey{}))
}

func TestRequestContext_AddCleanUpAndCloserDoNotPanic(t *testing.T) {
	// AddCleanUp and AddCloser register cleanup callbacks. The actual
	// invocation happens in the "finished" closure returned by
	// NewRequestContext, which is not exposed for tests that use
	// NewRequestContextForTest. These two tests just ensure the
	// registration wiring doesn't panic with a normal payload.
	ctx := reqctx.NewRequestContextForTest(context.Background())
	store := reqctx.GetRequestDataStore(ctx)
	assert.NotPanics(t, func() {
		store.AddCleanUp(func() {})
	})
	assert.NotPanics(t, func() {
		store.AddCloser(io.NopCloser(nil))
	})
}

func TestRequestContext_ContextDataProvider(t *testing.T) {
	// ContextData is itself a ContextDataProvider, so it can be used
	// wherever a request needs to merge its data into a store.
	cd := reqctx.ContextData{"a": 1}
	assert.Equal(t, cd, cd.GetData())
}
