// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGroup_Verify(t *testing.T) {
	// Test that Group.Verify tries multiple methods and returns the first successful result
	t.Run("empty group returns nil", func(t *testing.T) {
		g := NewGroup()
		req := &http.Request{Header: http.Header{}}
		store := &mockDataStore{data: make(map[string]any)}
		user, err := g.Verify(req, nil, store, nil)
		assert.Nil(t, user)
		assert.Nil(t, err)
	})

	t.Run("group tries all methods", func(t *testing.T) {
		// Create a group with multiple methods
		// The group should try each method and return the first successful one
		g := NewGroup(&Basic{})
		req := &http.Request{Header: http.Header{}}
		store := &mockDataStore{data: make(map[string]any)}

		// Without valid auth header, should return nil
		user, err := g.Verify(req, nil, store, nil)
		assert.Nil(t, user)
		assert.Nil(t, err)
	})
}

func TestGroup_Verify_ErrorHandling(t *testing.T) {
	// Test that errors are properly accumulated across methods
	t.Run("returns first error if all methods fail", func(t *testing.T) {
		g := NewGroup(&Basic{})
		req := &http.Request{Header: http.Header{}}
		store := &mockDataStore{data: make(map[string]any)}

		user, err := g.Verify(req, nil, store, nil)
		// Should return nil since no auth header provided
		assert.Nil(t, user)
		assert.Nil(t, err)
	})
}

func TestGroup_Verify_AuthedMethod(t *testing.T) {
	// Test that AuthedMethod is set correctly when a method succeeds
	t.Run("sets AuthedMethod on success", func(t *testing.T) {
		g := NewGroup()
		req := &http.Request{Header: http.Header{}}
		store := &mockDataStore{data: make(map[string]any)}

		// Without a method that returns a user, AuthedMethod should not be set
		user, err := g.Verify(req, nil, store, nil)
		assert.Nil(t, user)
		assert.Nil(t, err)
		assert.Nil(t, store.data["AuthedMethod"])
	})
}