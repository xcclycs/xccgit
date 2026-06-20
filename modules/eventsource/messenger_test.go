// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package eventsource

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMessengerRegister(t *testing.T) {
	m := NewMessenger(1)
	channel := m.Register()
	assert.NotNil(t, channel)
}

func TestMessengerUnregister(t *testing.T) {
	m := NewMessenger(2)
	channel := m.Register()

	empty := m.Unregister(channel)
	assert.True(t, empty)
}

func TestMessengerUnregisterNonExistent(t *testing.T) {
	m := NewMessenger(3)
	channel := m.Register()
	m.Unregister(channel)

	m.Unregister(channel)
}

func TestMessengerUnregisterAll(t *testing.T) {
	m := NewMessenger(4)
	m.Register()
	m.Register()

	m.UnregisterAll()

	assert.Empty(t, m.channels)
}

func TestMessengerSendMessage(t *testing.T) {
	m := NewMessenger(5)
	channel := m.Register()
	defer m.Unregister(channel)

	event := &Event{
		Name: "test",
		Data: "hello",
	}

	m.SendMessage(event)

	select {
	case received := <-channel:
		assert.Equal(t, "test", received.Name)
		assert.Equal(t, "hello", received.Data)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for message")
	}
}

func TestMessengerSendMessageToMultipleChannels(t *testing.T) {
	m := NewMessenger(6)
	channel1 := m.Register()
	channel2 := m.Register()
	defer m.Unregister(channel1)
	defer m.Unregister(channel2)

	event := &Event{
		Name: "multi",
		Data: "broadcast",
	}

	m.SendMessage(event)

	received1 := <-channel1
	received2 := <-channel2

	assert.Equal(t, "multi", received1.Name)
	assert.Equal(t, "broadcast", received1.Data)
	assert.Equal(t, "multi", received2.Name)
	assert.Equal(t, "broadcast", received2.Data)
}

func TestMessengerSendMessageBlocking(t *testing.T) {
	m := NewMessenger(7)
	channel := m.Register()
	defer m.Unregister(channel)

	event := &Event{
		Name: "blocking",
		Data: "test",
	}

	done := make(chan struct{})
	go func() {
		m.SendMessageBlocking(event)
		close(done)
	}()

	select {
	case received := <-channel:
		assert.Equal(t, "blocking", received.Name)
		assert.Equal(t, "test", received.Data)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for message")
	}

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for SendMessageBlocking to complete")
	}
}

func TestMessengerConcurrentSend(t *testing.T) {
	m := NewMessenger(8)
	channel := m.Register()
	defer m.Unregister(channel)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			event := &Event{
				Name: "concurrent",
				Data: id,
			}
			m.SendMessage(event)
		}(i)
	}

	wg.Wait()

	received := make(map[int]bool)
	for i := 0; i < 10; i++ {
		select {
		case ev := <-channel:
			received[ev.Data.(int)] = true
		case <-time.After(time.Second):
			t.Fatal("timeout waiting for message")
		}
	}

	assert.Len(t, received, 10)
}

func TestMessengerSendToFullChannel(t *testing.T) {
	m := NewMessenger(9)
	channel := make(chan *Event, 1)
	m.channels = append(m.channels, channel)

	event1 := &Event{Name: "first", Data: "1"}
	event2 := &Event{Name: "second", Data: "2"}

	m.SendMessage(event1)
	m.SendMessage(event2)

	select {
	case received := <-channel:
		assert.Equal(t, "first", received.Name)
	default:
		t.Fatal("expected first message")
	}

	select {
	case <-channel:
		t.Fatal("second message should have been dropped")
	default:
	}
}