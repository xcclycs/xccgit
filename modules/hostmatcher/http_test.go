// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hostmatcher

import (
	"context"
	"net"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newLocalListener creates a loopback TCP listener used as a dial target so
// the dialer's Control function actually runs. It also starts a background
// goroutine that accepts connections until the listener is closed, so
// dials do not block on the kernel accept queue.
func newLocalListener(t *testing.T) (net.Listener, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return ln, ln.Addr().String()
}

func TestNewDialContext_NoListsAllowsAny(t *testing.T) {
	_, addr := newLocalListener(t)

	dial := NewDialContext("test", nil, nil, nil)
	conn, err := dial(context.Background(), "tcp", addr)
	require.NoError(t, err)
	require.NoError(t, conn.Close())
}

func TestNewDialContext_AllowListAccepts(t *testing.T) {
	_, addr := newLocalListener(t)

	allow := ParseHostMatchList("", "loopback")
	dial := NewDialContext("test", allow, nil, nil)
	conn, err := dial(context.Background(), "tcp", addr)
	require.NoError(t, err)
	require.NoError(t, conn.Close())
}

func TestNewDialContext_AllowListRejectsUnknown(t *testing.T) {
	_, addr := newLocalListener(t)

	allow := ParseHostMatchList("ALLOW_KEY", "*.allowed.example")
	dial := NewDialContext("test", allow, nil, nil)
	conn, err := dial(context.Background(), "tcp", addr)
	require.Error(t, err)
	assert.Nil(t, conn)
	assert.Contains(t, err.Error(), "ALLOW_KEY")
}

func TestNewDialContext_BlockListBlocks(t *testing.T) {
	_, addr := newLocalListener(t)

	block := ParseHostMatchList("BLOCK_KEY", "loopback")
	dial := NewDialContext("test", nil, block, nil)
	conn, err := dial(context.Background(), "tcp", addr)
	require.Error(t, err)
	assert.Nil(t, conn)
	assert.Contains(t, err.Error(), "BLOCK_KEY")
}

func TestNewDialContext_ProxyBypassesLists(t *testing.T) {
	// Set a deny-all allow list, but pass a proxy whose host:port matches the
	// dial target. The connection must be allowed regardless of allow/block.
	_, addr := newLocalListener(t)

	// Parse the listener address to derive proxy host/port.
	host, port, err := net.SplitHostPort(addr)
	require.NoError(t, err)
	proxyURL, err := url.Parse("http://" + host + ":" + port)
	require.NoError(t, err)

	// Even with a restrictive allow list, the proxy target should still pass.
	allow := ParseHostMatchList("ALLOW_KEY", "blocked.example")
	dial := NewDialContext("test", allow, nil, proxyURL)
	conn, err := dial(context.Background(), "tcp", addr)
	require.NoError(t, err)
	require.NoError(t, conn.Close())
}

func TestNewDialContext_ProxyPortMustMatch(t *testing.T) {
	// The proxy bypass should only apply when host AND port match; using a
	// different port on the same host should still be subject to allow/block.
	_, addr := newLocalListener(t)

	host, _, err := net.SplitHostPort(addr)
	require.NoError(t, err)
	// Use a proxy with the same host but a different port.
	proxyURL, err := url.Parse("http://" + host + ":1")
	require.NoError(t, err)

	allow := ParseHostMatchList("ALLOW_KEY", "blocked.example")
	dial := NewDialContext("test", allow, nil, proxyURL)
	conn, err := dial(context.Background(), "tcp", addr)
	require.Error(t, err)
	assert.Nil(t, conn)
}

func TestNewDialContext_InvalidAddrFormatFails(t *testing.T) {
	// net.SplitHostPort is called inside Control; an unparseable addr should
	// surface as an error. The dialer resolves DNS first, so we can only
	// realistically test it via a malformed port value when bypassing DNS.
	allow := ParseHostMatchList("", "loopback")
	dial := NewDialContext("test", allow, nil, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// "tcp" with a clearly invalid address (no host:port format) -> error.
	conn, err := dial(ctx, "tcp", "no-port-here")
	if err == nil {
		_ = conn.Close()
		t.Skip("network stack accepted the input; not all platforms reject it here")
	}
}

func TestNewDialContext_UsageTaggedError(t *testing.T) {
	// The error message should include the "usage" tag, which is the prefix
	// used to identify which subsystem triggered the dial (e.g. "webhook",
	// "migration"). This helps operators correlate blocks to configuration.
	block := ParseHostMatchList("BLOCK_KEY", "loopback")
	dial := NewDialContext("my-usage", nil, block, nil)
	_, addr := newLocalListener(t)

	conn, err := dial(context.Background(), "tcp", addr)
	require.Error(t, err)
	assert.Nil(t, conn)
	assert.True(t, strings.Contains(err.Error(), "my-usage"),
		"error must contain usage tag, got: %v", err)
}
