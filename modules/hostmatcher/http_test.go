// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hostmatcher

import (
	"context"
	"net"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// startLoopbackServer starts a TCP listener on 127.0.0.1 and returns its
// host:port address plus a cleanup function. The listener is closed when the
// test ends, so test cases can dial to a real local address without depending
// on the network.
func startLoopbackServer(t *testing.T) (host, port, addr string, stop func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err, "listen on loopback")

	host, port, err = net.SplitHostPort(ln.Addr().String())
	require.NoError(t, err)

	// accept in background so the connection can complete
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	stop = func() {
		_ = ln.Close()
		wg.Wait()
	}
	return host, port, ln.Addr().String(), stop
}

func TestNewDialContextAllowListRejects(t *testing.T) {
	host, port, addr, stop := startLoopbackServer(t)
	defer stop()

	// allowList only allows "example.com", so the loopback address must be denied.
	allowList := ParseHostMatchList("ALLOW", "example.com")
	dial := NewDialContext("test", allowList, nil, nil)

	conn, err := dial(context.Background(), "tcp", addr)
	if conn != nil {
		_ = conn.Close()
	}
	require.Error(t, err, "expected dial to be rejected by allow list")
	assert.Contains(t, err.Error(), "can only call allowed HTTP servers")
	assert.Contains(t, err.Error(), host)
	assert.Contains(t, err.Error(), port)
}

func TestNewDialContextBlockListRejects(t *testing.T) {
	_, _, addr, stop := startLoopbackServer(t)
	defer stop()

	// No allow list, so block list applies. Loopback is blocked.
	blockList := ParseHostMatchList("BLOCK", "loopback")
	dial := NewDialContext("test", nil, blockList, nil)

	conn, err := dial(context.Background(), "tcp", addr)
	if conn != nil {
		_ = conn.Close()
	}
	require.Error(t, err, "expected dial to be rejected by block list")
	assert.Contains(t, err.Error(), "can not call blocked HTTP servers")
}

func TestNewDialContextNoListAllows(t *testing.T) {
	_, _, addr, stop := startLoopbackServer(t)
	defer stop()

	// Empty allow list and empty block list: dial must succeed.
	dial := NewDialContext("test", nil, nil, nil)
	conn, err := dial(context.Background(), "tcp", addr)
	require.NoError(t, err, "dial with no allow/block list should succeed")
	require.NotNil(t, conn)
	_ = conn.Close()
}

func TestNewDialContextProxyHostAlwaysAllowed(t *testing.T) {
	host, port, _, stop := startLoopbackServer(t)
	defer stop()

	// A real proxy URL pointing at the loopback listener. The hostmatcher must
	// always allow the proxy's host:port regardless of the allow/block lists.
	proxy, err := url.Parse("http://" + net.JoinHostPort(host, port))
	require.NoError(t, err)

	// Disallow the proxy host itself via the allow list; proxy exemption must
	// still let the connection through.
	allowList := ParseHostMatchList("ALLOW", "blocked.example.com")
	dial := NewDialContext("test", allowList, nil, proxy)

	conn, err := dial(context.Background(), "tcp", net.JoinHostPort(host, port))
	if conn != nil {
		_ = conn.Close()
	}
	require.NoError(t, err, "proxy host:port should be allowed via proxy exemption")
}

func TestNewDialContextProxyPortMismatchRejected(t *testing.T) {
	host, _, addr, stop := startLoopbackServer(t)
	defer stop()

	// Proxy is configured on a different port. The exemption only matches the
	// exact (host, port) pair, so the dial should be rejected by the allow list.
	proxy, err := url.Parse("http://" + net.JoinHostPort(host, "1"))
	require.NoError(t, err)

	allowList := ParseHostMatchList("ALLOW", "blocked.example.com")
	dial := NewDialContext("test", allowList, nil, proxy)

	conn, err := dial(context.Background(), "tcp", addr)
	if conn != nil {
		_ = conn.Close()
	}
	require.Error(t, err, "dialing a non-proxy port must not get the proxy exemption")
	assert.True(t, strings.Contains(err.Error(), "can only call allowed HTTP servers") ||
		strings.Contains(err.Error(), "connection refused"))
}
