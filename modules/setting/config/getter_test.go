// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package config

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCfgSecKeyGetter(t *testing.T) {
	SetCfgSecKeyGetter(nil)
	assert.Nil(t, GetCfgSecKeyGetter())

	testGetter := &mockCfgSecKeyGetter{}
	SetCfgSecKeyGetter(testGetter)
	assert.Same(t, testGetter, GetCfgSecKeyGetter())

	SetCfgSecKeyGetter(nil)
	assert.Nil(t, GetCfgSecKeyGetter())
}

func TestDynKeyGetter(t *testing.T) {
	SetDynGetter(nil)
	assert.Nil(t, GetDynGetter())

	testGetter := &mockDynKeyGetter{}
	SetDynGetter(testGetter)
	assert.Same(t, testGetter, GetDynGetter())

	SetDynGetter(nil)
	assert.Nil(t, GetDynGetter())
}

type mockCfgSecKeyGetter struct{}

func (m *mockCfgSecKeyGetter) GetValue(sec, key string) (v string, has bool) {
	return "test", true
}

type mockDynKeyGetter struct{}

func (m *mockDynKeyGetter) GetValue(ctx context.Context, key string) (v string, has bool) {
	return "test", true
}

func (m *mockDynKeyGetter) GetRevision(ctx context.Context) int {
	return 1
}

func (m *mockDynKeyGetter) InvalidateCache() {
}