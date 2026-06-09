// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package system

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type mockStateItem struct {
	name string
}

func (m *mockStateItem) Name() string {
	return m.name
}

func TestInit(t *testing.T) {
	err := Init()
	assert.NoError(t, err)
	assert.NotNil(t, AppState)
	assert.IsType(t, &DBStore{}, AppState)
}

func TestStateStoreInterface(t *testing.T) {
	assert.Implements(t, (*StateStore)(nil), &DBStore{})
}

func TestStateItemInterface(t *testing.T) {
	item := &mockStateItem{name: "test-item"}
	assert.Implements(t, (*StateItem)(nil), item)
	assert.Equal(t, "test-item", item.Name())
}

func TestAppStateInitiallyNil(t *testing.T) {
	originalState := AppState
	AppState = nil

	assert.Nil(t, AppState)

	err := Init()
	assert.NoError(t, err)
	assert.NotNil(t, AppState)

	AppState = originalState
}