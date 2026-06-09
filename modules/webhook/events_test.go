// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package webhook

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHookEvents_Get(t *testing.T) {
	testCases := []struct {
		name     string
		events   HookEvents
		event    HookEventType
		expected bool
	}{
		{
			name:     "Existing event",
			events:   HookEvents{HookEventPush: true, HookEventIssues: true},
			event:    HookEventPush,
			expected: true,
		},
		{
			name:     "Non-existing event",
			events:   HookEvents{HookEventPush: true},
			event:    HookEventIssues,
			expected: false,
		},
		{
			name:     "Empty events",
			events:   HookEvents{},
			event:    HookEventPush,
			expected: false,
		},
		{
			name:     "Nil events",
			events:   nil,
			event:    HookEventPush,
			expected: false,
		},
		{
			name:     "False value event",
			events:   HookEvents{HookEventPush: false},
			event:    HookEventPush,
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.events.Get(tc.event))
		})
	}
}

func TestHookEvent(t *testing.T) {
	hookEvent := &HookEvent{
		PushOnly:       true,
		SendEverything: false,
		ChooseEvents:   true,
		BranchFilter:   "main",
		HookEvents: HookEvents{
			HookEventPush: true,
		},
	}

	assert.True(t, hookEvent.PushOnly)
	assert.False(t, hookEvent.SendEverything)
	assert.True(t, hookEvent.ChooseEvents)
	assert.Equal(t, "main", hookEvent.BranchFilter)
	assert.True(t, hookEvent.HookEvents.Get(HookEventPush))
	assert.False(t, hookEvent.HookEvents.Get(HookEventIssues))
}