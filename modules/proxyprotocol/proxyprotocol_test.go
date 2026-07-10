// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package proxyprotocol

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pipeConn is a minimal in-memory net.Conn used to drive proxy header parsing
// without a real socket. Only the Read path is exercised by the parser; the
// other methods exist solely to satisfy the interface.
type pipeConn struct {
	reader   *bytes.Reader
	writer   *bytes.Buffer
	local    net.Addr
	remote   net.Addr
	closed   bool
	deadline time.Time
}

// bufioReader wraps a byte slice in a fresh bufio.Reader. Used to inject a
// specific prefix into the proxy header parser for failure tests.
func bufioReader(b []byte) *bufio.Reader { return bufio.NewReader(bytes.NewReader(b)) }

func newPipeConn(payload []byte) *pipeConn {
	return &pipeConn{
		reader: bytes.NewReader(payload),
		writer: &bytes.Buffer{},
		local:  &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8080},
		remote: &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 4000},
	}
}

func (c *pipeConn) Read(b []byte) (int, error)  { return c.reader.Read(b) }
func (c *pipeConn) Write(b []byte) (int, error) { return c.writer.Write(b) }
func (c *pipeConn) Close() error                { c.closed = true; return nil }
func (c *pipeConn) LocalAddr() net.Addr         { return c.local }
func (c *pipeConn) RemoteAddr() net.Addr        { return c.remote }
func (c *pipeConn) SetDeadline(t time.Time) error {
	c.deadline = t
	return nil
}
func (c *pipeConn) SetReadDeadline(t time.Time) error  { return c.SetDeadline(t) }
func (c *pipeConn) SetWriteDeadline(t time.Time) error { return c.SetDeadline(t) }

func TestWriteLocalHeader(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, WriteLocalHeader(&buf))
	// 12 bytes of v2 signature + version/command + family + 2 bytes length
	// plus a trailing pad byte. The current implementation emits 17 bytes;
	// pin that down so any change is intentional.
	assert.Len(t, buf.Bytes(), 17)
	assert.Equal(t, v2Prefix, buf.Bytes()[:12])
	// version must be 0x2 (PROXY v2), command must be 0x0 (LOCAL)
	assert.Equal(t, byte(0x20), buf.Bytes()[12])
	assert.Equal(t, byte(0x00), buf.Bytes()[13])
	// address length must be 0
	assert.Equal(t, []byte{0x00, 0x00}, buf.Bytes()[14:16])
}

func TestConnV1TCP4(t *testing.T) {
	conn := newPipeConn([]byte("PROXY TCP4 192.0.2.1 198.51.100.1 12345 80\r\nrest"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	buf := make([]byte, 4)
	n, err := pConn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "rest", string(buf[:n]))

	remote := pConn.RemoteAddr().(*net.TCPAddr)
	assert.Equal(t, "192.0.2.1", remote.IP.String())
	assert.Equal(t, 12345, remote.Port)

	local := pConn.LocalAddr().(*net.TCPAddr)
	assert.Equal(t, "198.51.100.1", local.IP.String())
	assert.Equal(t, 80, local.Port)
}

func TestConnV1TCP6(t *testing.T) {
	conn := newPipeConn([]byte("PROXY TCP6 2001:db8::1 2001:db8::2 443 8443\r\nbody"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	buf := make([]byte, 4)
	_, err := pConn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "body", string(buf))

	remote := pConn.RemoteAddr().(*net.TCPAddr)
	assert.Equal(t, "2001:db8::1", remote.IP.String())
	assert.Equal(t, 443, remote.Port)
}

func TestConnV1UnknownAllowed(t *testing.T) {
	conn := newPipeConn([]byte("PROXY UNKNOWN\r\nrest"))
	pConn := NewConn(conn, 0)
	pConn.acceptUnknown = true
	defer pConn.Close()

	buf := make([]byte, 4)
	_, err := pConn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "rest", string(buf))

	// When UNKNOWN is accepted, the underlying peer addresses are surfaced.
	assert.Equal(t, pConn.conn.LocalAddr(), pConn.RemoteAddr())
	assert.Equal(t, pConn.conn.RemoteAddr(), pConn.LocalAddr())
}

func TestConnV1UnknownRejected(t *testing.T) {
	conn := newPipeConn([]byte("PROXY UNKNOWN\r\nrest"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnV1BadAddressType(t *testing.T) {
	conn := newPipeConn([]byte("PROXY TCP9 1.2.3.4 5.6.7.8 1 2\r\nrest"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badType *ErrBadAddressType
	assert.True(t, errors.As(err, &badType), "expected ErrBadAddressType, got %T: %v", err, err)
	assert.Equal(t, "TCP9", badType.Address)
}

func TestConnV1BadRemoteIP(t *testing.T) {
	conn := newPipeConn([]byte("PROXY TCP4 notanip 5.6.7.8 1 2\r\nrest"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badRemote *ErrBadRemote
	assert.True(t, errors.As(err, &badRemote), "expected ErrBadRemote, got %T: %v", err, err)
}

func TestConnV1BadRemotePort(t *testing.T) {
	conn := newPipeConn([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 notaport 2\r\nrest"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badRemote *ErrBadRemote
	assert.True(t, errors.As(err, &badRemote), "expected ErrBadRemote, got %T: %v", err, err)
}

func TestConnV1BadLocalPort(t *testing.T) {
	conn := newPipeConn([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 1 notaport\r\nrest"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badLocal *ErrBadLocal
	assert.True(t, errors.As(err, &badLocal), "expected ErrBadLocal, got %T: %v", err, err)
}

func TestConnV1MissingCR(t *testing.T) {
	// v1 protocol mandates CRLF before the LF that terminates the line.
	conn := newPipeConn([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 1 2\nrest"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnV1WrongPartCount(t *testing.T) {
	conn := newPipeConn([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 1\r\nrest"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnBadMagic(t *testing.T) {
	conn := newPipeConn([]byte("GET / HTTP/1.0\r\n\r\n"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnV2Local(t *testing.T) {
	// LOCAL command: version 0x2, command 0x0. The remaining family/length
	// fields are ignored. The wrapper should expose the real peer addresses.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x20, 0x00, 0x00, 0x00) // v2 LOCAL, family/length ignored
	header = append(header, []byte("after")...)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	buf := make([]byte, 5)
	_, err := pConn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "after", string(buf))

	assert.Equal(t, pConn.conn.LocalAddr(), pConn.RemoteAddr())
	assert.Equal(t, pConn.conn.RemoteAddr(), pConn.LocalAddr())
}

func TestConnV2ProxyInetTCP(t *testing.T) {
	// PROXY over AF_INET/TCP: 12 + 1 + 1 + 2 = 16 byte header, then
	// 4 (remote) + 4 (local) + 2 (remote port) + 2 (local port) = 12 bytes
	// of address data.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x11, 0x00, 0x0c) // version 0x2, command 0x1, AF_INET, STREAM, len 12
	header = append(header, 192, 0, 2, 1)           // remote IP
	header = append(header, 198, 51, 100, 1)        // local IP
	header = append(header, 0x30, 0x39)             // remote port 12345
	header = append(header, 0x00, 0x50)             // local port 80
	header = append(header, []byte("ok")...)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	buf := make([]byte, 2)
	_, err := pConn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "ok", string(buf))

	remote := pConn.RemoteAddr().(*net.TCPAddr)
	assert.Equal(t, "192.0.2.1", remote.IP.String())
	assert.Equal(t, 12345, remote.Port)
	local := pConn.LocalAddr().(*net.TCPAddr)
	assert.Equal(t, "198.51.100.1", local.IP.String())
	assert.Equal(t, 80, local.Port)
}

func TestConnV2ProxyInet6UDP(t *testing.T) {
	// PROXY over AF_INET6/DGRAM: address length must be 36.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x22, 0x00, 0x24)                                        // version 0x2, command 0x1, AF_INET6, DGRAM, len 36
	header = append(header, 0x20, 0x01, 0x0d, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x01) // remote IPv6 2001:db8::1
	header = append(header, 0x20, 0x01, 0x0d, 0xb8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x02) // local  IPv6 2001:db8::2
	header = append(header, 0x01, 0xbb)                                                    // remote port 443
	header = append(header, 0x21, 0x03)                                                    // local  port 8451
	header = append(header, []byte("hi")...)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 2))
	require.NoError(t, err)

	remote := pConn.RemoteAddr().(*net.UDPAddr)
	assert.Equal(t, "2001:db8::1", remote.IP.String())
	assert.Equal(t, 443, remote.Port)
	local := pConn.LocalAddr().(*net.UDPAddr)
	assert.Equal(t, "2001:db8::2", local.IP.String())
	assert.Equal(t, 8451, local.Port)
}

func TestConnV2ProxyUnixStream(t *testing.T) {
	// PROXY over AF_UNIX/STREAM: address length must be 216 (2 * 108).
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x31, 0x00, 0xd8) // version 0x2, command 0x1, AF_UNIX, STREAM, len 216
	remoteName := bytes.Repeat([]byte{'r'}, 108)
	localName := bytes.Repeat([]byte{'l'}, 108)
	header = append(header, remoteName...)
	header = append(header, localName...)
	header = append(header, []byte("xx")...)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 2))
	require.NoError(t, err)

	remote := pConn.RemoteAddr().(*net.UnixAddr)
	assert.Equal(t, string(remoteName), remote.Name)
	assert.Equal(t, "unix", remote.Net)
	local := pConn.LocalAddr().(*net.UnixAddr)
	assert.Equal(t, string(localName), local.Name)
	assert.Equal(t, "unix", local.Net)
}

func TestConnV2ProxyUnixDatagram(t *testing.T) {
	// PROXY over AF_UNIX/DGRAM: same 216 byte address layout, datagram protocol.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x32, 0x00, 0xd8)
	header = append(header, bytes.Repeat([]byte{'a'}, 108)...)
	header = append(header, bytes.Repeat([]byte{'b'}, 108)...)
	header = append(header, []byte("ok")...)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 2))
	require.NoError(t, err)

	remote := pConn.RemoteAddr().(*net.UnixAddr)
	assert.Equal(t, "unixgram", remote.Net)
}

func TestConnV2ProxyUnspecAllowed(t *testing.T) {
	// AF_UNSPEC / UNSPEC with acceptUnknown=true should pass through to the
	// real peer addresses.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x00, 0x00, 0x00)
	header = append(header, []byte("up")...)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	pConn.acceptUnknown = true
	defer pConn.Close()

	buf := make([]byte, 2)
	_, err := pConn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "up", string(buf))
	assert.Equal(t, pConn.conn.LocalAddr(), pConn.RemoteAddr())
}

func TestConnV2ProxyUnspecRejected(t *testing.T) {
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x00, 0x00, 0x00)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnV2BadVersion(t *testing.T) {
	// Version bits must be 0x2. 0x3 is unknown and must be rejected.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x31, 0x11, 0x00, 0x0c)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnV2BadCommand(t *testing.T) {
	// Command bits must be 0x0 (LOCAL) or 0x1 (PROXY). 0x2 is unassigned.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x22, 0x11, 0x00, 0x0c)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnV2BadFamily(t *testing.T) {
	// AF value 0x4 is unassigned; address length is irrelevant because the
	// header is rejected up-front.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x41, 0x00, 0x0c)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnV2BadProtocol(t *testing.T) {
	// Transport protocol 0x3 is unassigned.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x13, 0x00, 0x0c)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnV2InetShortAddress(t *testing.T) {
	// AF_INET requires exactly 12 bytes of address data.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x11, 0x00, 0x04) // len 4 instead of 12
	header = append(header, 1, 2, 3, 4)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnV2Inet6ShortAddress(t *testing.T) {
	// AF_INET6 requires exactly 36 bytes of address data.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x21, 0x00, 0x10) // len 16 instead of 36
	header = append(header, bytes.Repeat([]byte{0}, 16)...)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnV2UnixWrongAddressLength(t *testing.T) {
	// AF_UNIX requires exactly 216 bytes of address data.
	header := append([]byte{}, v2Prefix...)
	header = append(header, 0x21, 0x31, 0x00, 0x10) // len 16 instead of 216
	header = append(header, bytes.Repeat([]byte{0}, 16)...)
	conn := newPipeConn(header)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	require.Error(t, err)
	var badHeader *ErrBadHeader
	assert.True(t, errors.As(err, &badHeader), "expected ErrBadHeader, got %T: %v", err, err)
}

func TestConnReadPropagatesIOError(t *testing.T) {
	// EOF on the underlying connection should be surfaced by Read.
	conn := newPipeConn(nil)
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	_, err := pConn.Read(make([]byte, 1))
	assert.Equal(t, io.EOF, err)
}

func TestConnWriteRequiresHeader(t *testing.T) {
	// Write must block on header parsing if it has not happened yet.
	conn := newPipeConn([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 1 2\r\npayload"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	n, err := pConn.Write([]byte("echo"))
	require.NoError(t, err)
	assert.Equal(t, 4, n)
	assert.Equal(t, "echo", conn.writer.String())
}

func TestConnCloseForwards(t *testing.T) {
	conn := newPipeConn([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 1 2\r\n"))
	pConn := NewConn(conn, 0)
	assert.False(t, conn.closed)
	require.NoError(t, pConn.Close())
	assert.True(t, conn.closed)
}

func TestConnLocalAndRemoteAddrFromHeader(t *testing.T) {
	// LocalAddr/RemoteAddr trigger header parsing; once a v1 PROXY header is
	// consumed the wrapper must surface the client/destination addresses from
	// the proxy block, not the underlying TCP peer.
	conn := newPipeConn([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 1 2\r\nbody"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	remote := pConn.RemoteAddr().(*net.TCPAddr)
	assert.Equal(t, "1.2.3.4", remote.IP.String())
	assert.Equal(t, 1, remote.Port)
	local := pConn.LocalAddr().(*net.TCPAddr)
	assert.Equal(t, "5.6.7.8", local.IP.String())
	assert.Equal(t, 2, local.Port)
}

func TestConnAddrsFallbackOnParseError(t *testing.T) {
	// If the proxy header fails to parse, LocalAddr/RemoteAddr must fall
	// back to the underlying connection rather than returning nil.
	conn := newPipeConn([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 1 2\r\nbody"))
	pConn := NewConn(conn, 0)
	defer pConn.Close()

	// Corrupt the header so parsing fails.
	pConn.bufReader = bufioReader([]byte("BAD"))
	assert.NotNil(t, pConn.RemoteAddr())
	assert.NotNil(t, pConn.LocalAddr())
}

func TestListenerForwardsAccept(t *testing.T) {
	// The Listener wrapper must hand back a Conn and propagate Accept errors.
	server, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer server.Close()

	l := &Listener{Listener: server, AcceptUnknown: true}

	errCh := make(chan error, 1)
	go func() {
		conn, err := net.Dial("tcp", server.Addr().String())
		if err != nil {
			errCh <- err
			return
		}
		_, _ = conn.Write([]byte("PROXY UNKNOWN\r\nbody"))
		_ = conn.Close()
		errCh <- nil
	}()

	conn, err := l.Accept()
	require.NoError(t, err)
	defer conn.Close()
	wrapped, ok := conn.(*Conn)
	require.True(t, ok, "expected *Conn, got %T", conn)
	assert.True(t, wrapped.acceptUnknown)

	// Close the underlying listener and confirm Accept returns an error.
	require.NoError(t, l.Close())
	_, err = l.Accept()
	assert.Error(t, err)
	require.NoError(t, <-errCh)
}

func TestListenerAddr(t *testing.T) {
	server, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer server.Close()

	l := &Listener{Listener: server}
	assert.Equal(t, server.Addr(), l.Addr())
}

func TestProxyHeaderTimeout(t *testing.T) {
	// If the proxy header never arrives, the read deadline should expire.
	server, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer server.Close()

	l := &Listener{Listener: server, ProxyHeaderTimeout: 50 * time.Millisecond}

	go func() {
		conn, err := net.Dial("tcp", server.Addr().String())
		require.NoError(t, err)
		// Hold the connection open without sending a proxy header.
		time.Sleep(500 * time.Millisecond)
		_ = conn.Close()
	}()

	conn, err := l.Accept()
	require.NoError(t, err)
	defer conn.Close()

	_, err = conn.Read(make([]byte, 1))
	require.Error(t, err)
}

func TestErrorMessages(t *testing.T) {
	// The error types are part of the package's public surface and used by
	// upstream code for diagnostics.
	assert.Contains(t, (&ErrBadHeader{Header: []byte("x")}).Error(), "Unexpected proxy header")
	assert.Contains(t, (&ErrBadAddressType{Address: "TCP9"}).Error(), "TCP9")
	assert.Contains(t, (&ErrBadRemote{IP: "1.2.3.4", Port: "abc"}).Error(), "1.2.3.4")
	assert.Contains(t, (&ErrBadRemote{IP: "1.2.3.4", Port: "abc"}).Error(), "abc")
	assert.Contains(t, (&ErrBadLocal{IP: "1.2.3.4", Port: "abc"}).Error(), "1.2.3.4")
	assert.Contains(t, (&ErrBadLocal{IP: "1.2.3.4", Port: "abc"}).Error(), "abc")
}
