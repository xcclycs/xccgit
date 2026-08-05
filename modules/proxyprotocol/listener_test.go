// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package proxyprotocol

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockListener struct {
	conn       net.Conn
	acceptErr  error
	closed     bool
	acceptCall int
	addr       net.Addr
}

func newMockListener(conn net.Conn, acceptErr error, addr net.Addr) *mockListener {
	return &mockListener{conn: conn, acceptErr: acceptErr, addr: addr}
}

func (m *mockListener) Accept() (net.Conn, error) {
	m.acceptCall++
	if m.acceptCall == 1 {
		return m.conn, m.acceptErr
	}
	// Return nil after first call to prevent infinite loops
	return nil, net.ErrClosed
}

func (m *mockListener) Close() error { m.closed = true; return nil }
func (m *mockListener) Addr() net.Addr {
	if m.addr != nil {
		return m.addr
	}
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 3000}
}

func TestListener_Addr(t *testing.T) {
	innerAddr := &net.TCPAddr{IP: net.ParseIP("192.0.2.1"), Port: 8080}
	inner := newMockListener(nil, nil, innerAddr)
	p := &Listener{Listener: inner, ProxyHeaderTimeout: 10 * time.Second}
	assert.Equal(t, innerAddr, p.Addr())
}

func TestListener_Close(t *testing.T) {
	inner := newMockListener(nil, nil, nil)
	p := &Listener{Listener: inner}
	err := p.Close()
	require.NoError(t, err)
	assert.True(t, inner.closed)
}

func TestListener_Accept_ErrorPassthrough(t *testing.T) {
	inner := newMockListener(nil, net.ErrClosed, nil)
	p := &Listener{Listener: inner}
	_, err := p.Accept()
	require.ErrorIs(t, err, net.ErrClosed)
}

func TestListener_Accept_WrapsConn(t *testing.T) {
	data := []byte("PROXY TCP4 203.0.113.1 198.51.100.1 5555 80\r\nhello")
	origRemote := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1111}
	origLocal := &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222}
	mock := newMockConn(data, origRemote, origLocal)
	inner := newMockListener(mock, nil, nil)

	p := &Listener{
		Listener:           inner,
		ProxyHeaderTimeout: 5 * time.Second,
		AcceptUnknown:      true,
	}

	conn, err := p.Accept()
	require.NoError(t, err)
	require.NotNil(t, conn)

	// The returned conn should be *Conn
	ppConn, ok := conn.(*Conn)
	require.True(t, ok, "expected *Conn, got %T", conn)
	assert.Equal(t, 5*time.Second, ppConn.proxyHeaderTimeout)
	assert.True(t, ppConn.acceptUnknown)

	// Read data to trigger header parse
	buf := make([]byte, 5)
	n, err := ppConn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, 5, n)
	assert.Equal(t, "hello", string(buf))

	expectedRemote := &net.TCPAddr{IP: net.ParseIP("203.0.113.1"), Port: 5555}
	assert.Equal(t, expectedRemote, ppConn.RemoteAddr())
}
