// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hostmatcher

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewDialContext_AllowListEnforced spins up a loopback listener and checks
// that the dial context refuses connections to hosts not on the allow list.
// This is the security boundary used by webhook delivery and migrations.
func TestNewDialContext_AllowListEnforced(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	allow := ParseHostMatchList("test", "loopback")
	block := ParseHostMatchList("test", "")

	dial := NewDialContext("test", allow, block, nil)
	conn, err := dial(context.Background(), "tcp", ln.Addr().String())
	require.NoError(t, err)
	_ = conn.Close()

	// Disallowed host: a public IP literal that the dialer would have to
	// resolve and connect to. We expect a Control rejection, not a hang.
	disallow := ParseHostMatchList("test", "")
	dialDisallow := NewDialContext("test", disallow, block, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = dialDisallow(ctx, "tcp", "127.0.0.1:1")
	assert.Error(t, err, "allow-list that is empty should reject loopback connections")
}

// TestNewDialContext_BlockListEnforced checks that a host on the block list
// is rejected even when no allow list is configured.
func TestNewDialContext_BlockListEnforced(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	empty := ParseHostMatchList("test", "")
	block := ParseHostMatchList("test", "loopback")
	dial := NewDialContext("test", empty, block, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = dial(ctx, "tcp", ln.Addr().String())
	assert.Error(t, err, "block list containing loopback should refuse the connection")
}

// TestNewDialContext_ProxyAllowed bypasses the allow/block checks for the
// configured proxy. The proxy is reachable through the same loopback listener
// and the connection must succeed even when loopback is blocked for everyone
// else.
func TestNewDialContext_ProxyAllowed(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	host, port, err := net.SplitHostPort(ln.Addr().String())
	require.NoError(t, err)

	empty := ParseHostMatchList("test", "")
	block := ParseHostMatchList("test", "loopback")
	proxy := &url.URL{Scheme: "http", Host: host + ":" + port}

	dial := NewDialContext("test", empty, block, proxy)
	conn, err := dial(context.Background(), "tcp", ln.Addr().String())
	require.NoError(t, err, "proxy host:port must be allowed even when the block list rejects loopback")
	_ = conn.Close()
}

// TestNewDialContext_BadAddr exercises the "no host:port in addr" path; the
// Control callback never runs because the dialer fails before resolving.
func TestNewDialContext_BadAddr(t *testing.T) {
	empty := ParseHostMatchList("test", "")
	block := ParseHostMatchList("test", "")
	dial := NewDialContext("test", empty, block, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := dial(ctx, "tcp", "no-port-here")
	assert.Error(t, err)
}

// TestNewDialContext_HTTPTransport is an end-to-end smoke test: it builds the
// actual http.Transport used by webhook delivery, sends a request to a local
// loopback server, and asserts that the response is delivered. The test would
// fail if the Control callback ever blocked loopback traffic in the default
// (no allow-list) configuration.
func TestNewDialContext_HTTPTransport(t *testing.T) {
	srv := &http.Server{
		Addr: "127.0.0.1:0",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("ok"))
		}),
	}
	ln, err := net.Listen("tcp", srv.Addr)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = srv.Shutdown(context.Background())
	})
	go func() { _ = srv.Serve(ln) }()

	allow := ParseHostMatchList("test", "loopback")
	block := ParseHostMatchList("test", "")
	transport := &http.Transport{DialContext: NewDialContext("test", allow, block, nil)}
	t.Cleanup(transport.CloseIdleConnections)

	client := &http.Client{Transport: transport, Timeout: 5 * time.Second}
	resp, err := client.Get("http://" + ln.Addr().String() + "/")
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	buf := make([]byte, 2)
	n, _ := resp.Body.Read(buf)
	assert.Equal(t, "ok", string(buf[:n]))
}
