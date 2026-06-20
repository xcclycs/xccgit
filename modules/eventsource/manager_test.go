// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package eventsource

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManagerRegisterUnregister(t *testing.T) {
	m := GetManager()
	m.UnregisterAll()

	uid := int64(1)
	channel := m.Register(uid)
	require.NotNil(t, channel)

	m.Unregister(uid, channel)
}

func TestManagerSendMessage(t *testing.T) {
	m := GetManager()
	m.UnregisterAll()

	uid := int64(2)
	channel := m.Register(uid)
	defer m.Unregister(uid, channel)

	event := &Event{
		Name: "test",
		Data: "hello",
	}

	m.SendMessage(uid, event)

	select {
	case received := <-channel:
		assert.Equal(t, "test", received.Name)
		assert.Equal(t, "hello", received.Data)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for message")
	}
}

func TestManagerSendMessageBlocking(t *testing.T) {
	m := GetManager()
	m.UnregisterAll()

	uid := int64(3)
	channel := m.Register(uid)
	defer m.Unregister(uid, channel)

	event := &Event{
		Name: "blocking_test",
		Data: "blocking_data",
	}

	done := make(chan struct{})
	go func() {
		m.SendMessageBlocking(uid, event)
		close(done)
	}()

	select {
	case received := <-channel:
		assert.Equal(t, "blocking_test", received.Name)
		assert.Equal(t, "blocking_data", received.Data)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for message")
	}

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for SendMessageBlocking to complete")
	}
}

func TestManagerMultipleChannels(t *testing.T) {
	m := GetManager()
	m.UnregisterAll()

	uid := int64(4)
	channel1 := m.Register(uid)
	channel2 := m.Register(uid)
	defer m.Unregister(uid, channel1)
	defer m.Unregister(uid, channel2)

	event := &Event{
		Name: "multi",
		Data: "broadcast",
	}

	m.SendMessage(uid, event)

	received1 := <-channel1
	received2 := <-channel2

	assert.Equal(t, "multi", received1.Name)
	assert.Equal(t, "broadcast", received1.Data)
	assert.Equal(t, "multi", received2.Name)
	assert.Equal(t, "broadcast", received2.Data)
}

func TestManagerUnregisterAll(t *testing.T) {
	m := GetManager()
	m.UnregisterAll()

	uid := int64(5)
	channel := m.Register(uid)

	m.UnregisterAll()

	event := &Event{
		Name: "test",
		Data: "hello",
	}
	m.SendMessage(uid, event)

	select {
	case <-channel:
		t.Fatal("should not receive message after unregister")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestManagerConcurrentAccess(t *testing.T) {
	m := GetManager()
	m.UnregisterAll()

	var wg sync.WaitGroup
	uid := int64(6)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			channel := m.Register(uid)
			time.Sleep(10 * time.Millisecond)
			m.Unregister(uid, channel)
		}()
	}

	wg.Wait()
}

func TestManagerSendToNonExistentUser(t *testing.T) {
	m := GetManager()
	m.UnregisterAll()

	event := &Event{
		Name: "test",
		Data: "hello",
	}

	assert.NotPanics(t, func() {
		m.SendMessage(999, event)
	})
	assert.NotPanics(t, func() {
		m.SendMessageBlocking(999, event)
	})
}