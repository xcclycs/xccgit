// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hostmatcher

import (
	"context"
	"net"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// startLoopbackListener starts a TCP listener on 127.0.0.1 with a random port.
// The caller must Close it. It returns the host:port string that can be used
// to dial the listener, and the underlying listener.
func startLoopbackListener(t *testing.T) (net.Listener, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	return ln, ln.Addr().String()
}

func TestNewDialContext(t *testing.T) {
	// Start a real TCP listener so a successful dial is deterministic and
	// does not depend on any external network. All tests dial this address.
	ln, addr := startLoopbackListener(t)
	defer ln.Close()

	_, port, err := net.SplitHostPort(addr)
	require.NoError(t, err)

	t.Run("block list blocks the host", func(t *testing.T) {
		blockList := ParseHostMatchList("BLOCK_LIST", "127.0.0.1")
		dial := NewDialContext("test", nil, blockList, nil)

		_, err := dial(context.Background(), "tcp", "127.0.0.1:"+port)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "can not call blocked HTTP servers")
		assert.Contains(t, err.Error(), "BLOCK_LIST")
	})

	t.Run("allow list allows the host", func(t *testing.T) {
		allowList := ParseHostMatchList("ALLOW_LIST", "127.0.0.1")
		dial := NewDialContext("test", allowList, nil, nil)

		conn, err := dial(context.Background(), "tcp", "127.0.0.1:"+port)
		require.NoError(t, err)
		_ = conn.Close()
	})

	t.Run("allow list denies a host that is not in it", func(t *testing.T) {
		allowList := ParseHostMatchList("ALLOW_LIST", "10.0.0.1")
		dial := NewDialContext("test", allowList, nil, nil)

		_, err := dial(context.Background(), "tcp", "127.0.0.1:"+port)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "can only call allowed HTTP servers")
		assert.Contains(t, err.Error(), "ALLOW_LIST")
	})

	t.Run("host present in both lists is still denied by the block list", func(t *testing.T) {
		// A host that matches both lists must still be rejected. The
		// implementation defers the block-list error until after the
		// allow-list check, so the block message is the one returned
		// when the host is on both lists.
		allowList := ParseHostMatchList("ALLOW_LIST", "127.0.0.1")
		blockList := ParseHostMatchList("BLOCK_LIST", "127.0.0.1")
		dial := NewDialContext("test", allowList, blockList, nil)

		_, err := dial(context.Background(), "tcp", "127.0.0.1:"+port)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "can not call blocked HTTP servers")
	})

	t.Run("host in block list but not in allow list is denied", func(t *testing.T) {
		// The allow list permits a different host. Our target is blocked
		// and not on the allow list, so the connection is denied. The
		// allow-list check runs first and is the message returned.
		allowList := ParseHostMatchList("ALLOW_LIST", "10.0.0.1")
		blockList := ParseHostMatchList("BLOCK_LIST", "127.0.0.1")
		dial := NewDialContext("test", allowList, blockList, nil)

		_, err := dial(context.Background(), "tcp", "127.0.0.1:"+port)
		require.Error(t, err)
		// Accept either message: the function surfaces the allow-list
		// violation first, but the block list is the underlying reason.
		denied := strings.Contains(err.Error(), "can only call allowed HTTP servers") ||
			strings.Contains(err.Error(), "can not call blocked HTTP servers")
		assert.True(t, denied, "expected a denial error, got: %v", err)
	})

	t.Run("nil allow list and nil block list permit any host", func(t *testing.T) {
		dial := NewDialContext("test", nil, nil, nil)

		conn, err := dial(context.Background(), "tcp", "127.0.0.1:"+port)
		require.NoError(t, err)
		_ = conn.Close()
	})

	t.Run("invalid address without port is rejected", func(t *testing.T) {
		dial := NewDialContext("test", nil, nil, nil)

		// "127.0.0.1" has no port; SplitHostPort inside Control must fail.
		_, err := dial(context.Background(), "tcp", "127.0.0.1")
		require.Error(t, err)
	})

	t.Run("proxy host is always allowed even when block list would deny it", func(t *testing.T) {
		blockList := ParseHostMatchList("BLOCK_LIST", "127.0.0.1")
		proxyURL, err := url.Parse("http://127.0.0.1:" + port)
		require.NoError(t, err)
		dial := NewDialContext("test", nil, blockList, proxyURL)

		// Dialing the proxy's own host:port must succeed even though the
		// block list covers that host.
		conn, err := dial(context.Background(), "tcp", "127.0.0.1:"+port)
		require.NoError(t, err)
		_ = conn.Close()
	})

	t.Run("proxy allow is limited to the proxy port", func(t *testing.T) {
		// The proxy is on the listener port. Dialing a different port
		// on the same host should fall through to the block list check.
		blockList := ParseHostMatchList("BLOCK_LIST", "127.0.0.1")
		proxyURL, err := url.Parse("http://127.0.0.1:" + port)
		require.NoError(t, err)
		dial := NewDialContext("test", nil, blockList, proxyURL)

		// Pick a different ephemeral port on loopback to ensure we are not
		// accidentally re-dialing the proxy port.
		otherPort := pickUnusedLoopbackPort(t)
		_, err = dial(context.Background(), "tcp", "127.0.0.1:"+otherPort)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "can not call blocked HTTP servers")
	})

	t.Run("wildcard pattern in allow list permits all hosts", func(t *testing.T) {
		allowList := ParseHostMatchList("ALLOW_LIST", "*")
		dial := NewDialContext("test", allowList, nil, nil)

		conn, err := dial(context.Background(), "tcp", "127.0.0.1:"+port)
		require.NoError(t, err)
		_ = conn.Close()
	})

	t.Run("CIDR network in block list blocks the host", func(t *testing.T) {
		// 127.0.0.0/8 covers every loopback address.
		blockList := ParseHostMatchList("BLOCK_LIST", "127.0.0.0/8")
		dial := NewDialContext("test", nil, blockList, nil)

		_, err := dial(context.Background(), "tcp", "127.0.0.1:"+port)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "can not call blocked HTTP servers")
	})

	t.Run("usage label is included in block error", func(t *testing.T) {
		blockList := ParseHostMatchList("BLOCK_LIST", "127.0.0.1")
		dial := NewDialContext("webhook", nil, blockList, nil)

		_, err := dial(context.Background(), "tcp", "127.0.0.1:"+port)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "webhook")
	})
}

// pickUnusedLoopbackPort returns a port number on 127.0.0.1 that is almost
// certainly not in use. It opens a listener on port 0, captures the assigned
// port, and immediately closes the listener. The window in which another
// process could grab the port is small enough that the test can rely on the
// dial failing for connection-refused rather than succeeding.
func pickUnusedLoopbackPort(t *testing.T) string {
	t.Helper()
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	_, port, err := net.SplitHostPort(probe.Addr().String())
	require.NoError(t, err)
	require.NoError(t, probe.Close())
	return port
}
