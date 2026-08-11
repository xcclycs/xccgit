// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package process

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProcessContext_GetPID(t *testing.T) {
	baseCtx := context.Background()
	pCtx := &Context{Context: baseCtx, pid: "abc123"}
	assert.Equal(t, IDType("abc123"), pCtx.GetPID())
}

func TestProcessContext_Value_ReturnsSelfForProcessContextKey(t *testing.T) {
	baseCtx := context.Background()
	pCtx := &Context{Context: baseCtx, pid: "p1"}

	got := pCtx.Value(ProcessContextKey)
	assert.Same(t, pCtx, got, "Value(ProcessContextKey) should return the Context itself")
}

func TestProcessContext_Value_DefersToInnerContext(t *testing.T) {
	type ctxKey string
	key := ctxKey("mykey")
	inner := context.WithValue(context.Background(), key, "hello")
	pCtx := &Context{Context: inner, pid: "p2"}

	assert.Equal(t, "hello", pCtx.Value(key))
	assert.Nil(t, pCtx.Value("nonexistent"))
}

func TestProcessContext_GetParent_FromManager(t *testing.T) {
	pm := Manager{processMap: make(map[IDType]*process), next: 1}
	parentCtx, _, finished1 := pm.AddContext(context.Background(), "parent")
	defer finished1()
	childCtx, _, finished2 := pm.AddContext(parentCtx, "child")
	defer finished2()

	childPCtx := GetContext(childCtx)
	assert.NotNil(t, childPCtx)

	parent := childPCtx.GetParent()
	assert.NotNil(t, parent)
	assert.Equal(t, GetContext(parentCtx).GetPID(), parent.GetPID())
}

func TestGetContext_NilForPlainContext(t *testing.T) {
	assert.Nil(t, GetContext(context.Background()))
	assert.Nil(t, GetContext(context.TODO()))

	type ctxKey string
	ctx := context.WithValue(context.Background(), ctxKey("k"), "v")
	assert.Nil(t, GetContext(ctx))
}

func TestGetContext_FromEmbeddedContext(t *testing.T) {
	pCtx := &Context{Context: context.Background(), pid: "direct"}
	got := GetContext(pCtx)
	assert.Same(t, pCtx, got)
}

func TestGetContext_FromWrappedContext(t *testing.T) {
	inner := &Context{Context: context.Background(), pid: "inner"}
	wrapped := context.WithValue(inner, "other", "value")

	got := GetContext(wrapped)
	assert.Same(t, inner, got)
}

func TestGetPID_NilIfNone(t *testing.T) {
	assert.Equal(t, IDType(""), GetPID(context.Background()))
}

func TestGetPID_ReturnsPID(t *testing.T) {
	pCtx := &Context{Context: context.Background(), pid: "xyz"}
	assert.Equal(t, IDType("xyz"), GetPID(pCtx))
}

func TestGetParentPID_ReturnsCurrentPIDAsParentOfNil(t *testing.T) {
	pCtx := &Context{Context: context.Background(), pid: "cur"}
	assert.Equal(t, IDType("cur"), GetParentPID(pCtx))
}

func TestGetParentPID_EmptyForPlainContext(t *testing.T) {
	assert.Equal(t, IDType(""), GetParentPID(context.Background()))
}

func TestError_FormatAndUnwrap(t *testing.T) {
	innerErr := fmt.Errorf("inner fail")
	pe := &Error{
		PID:         "pid-1",
		Description: "checkout",
		Err:         innerErr,
		Stdout:      "some stdout",
		Stderr:      "some stderr",
	}

	msg := pe.Error()
	assert.Contains(t, msg, "pid-1")
	assert.Contains(t, msg, "checkout")
	assert.Contains(t, msg, "inner fail")
	assert.Contains(t, msg, "some stdout")
	assert.Contains(t, msg, "some stderr")

	assert.ErrorIs(t, pe, innerErr)
	assert.Same(t, innerErr, pe.Unwrap())
}

func TestError_EmptyFields(t *testing.T) {
	pe := &Error{}
	msg := pe.Error()
	assert.Contains(t, msg, "exec(:) failed")
	assert.Nil(t, pe.Unwrap())
}
