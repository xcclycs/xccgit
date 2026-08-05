// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package proxyprotocol

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockConn struct {
	*bytes.Reader
	remoteAddr net.Addr
	localAddr  net.Addr
	closed     bool
}

func newMockConn(data []byte, remoteAddr, localAddr net.Addr) *mockConn {
	return &mockConn{
		Reader:     bytes.NewReader(data),
		remoteAddr: remoteAddr,
		localAddr:  localAddr,
	}
}

func (m *mockConn) Read(p []byte) (int, error)         { return m.Reader.Read(p) }
func (m *mockConn) Write(p []byte) (int, error)        { return len(p), nil }
func (m *mockConn) Close() error                       { m.closed = true; return nil }
func (m *mockConn) LocalAddr() net.Addr                { return m.localAddr }
func (m *mockConn) RemoteAddr() net.Addr               { return m.remoteAddr }
func (m *mockConn) SetDeadline(t time.Time) error      { return nil }
func (m *mockConn) SetReadDeadline(t time.Time) error  { return nil }
func (m *mockConn) SetWriteDeadline(t time.Time) error { return nil }

func TestNewConn(t *testing.T) {
	remote := &net.TCPAddr{IP: net.ParseIP("192.168.1.1"), Port: 12345}
	local := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 80}
	mock := newMockConn([]byte("PROXY TCP4 203.0.113.1 198.51.100.1 5555 80\r\ndata"), remote, local)

	conn := NewConn(mock, 5*time.Second)
	require.NotNil(t, conn)
	assert.Equal(t, remote, conn.RemoteAddr()) // Before Read, returns original remote
	assert.Equal(t, local, conn.LocalAddr())
	assert.False(t, mock.closed)
}

func TestConn_Read_V1ProxyHeader_TCP4(t *testing.T) {
	// Format: PROXY TCP4 <src-ip> <dst-ip> <src-port> <dst-port>\r\n<data>
	data := []byte("PROXY TCP4 203.0.113.1 198.51.100.1 5555 80\r\nhello world")
	origRemote := &net.TCPAddr{IP: net.ParseIP("172.16.0.1"), Port: 9999}
	origLocal := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 80}
	mock := newMockConn(data, origRemote, origLocal)

	conn := NewConn(mock, 0)
	buf := make([]byte, 11)
	n, err := conn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, 11, n)
	assert.Equal(t, "hello world", string(buf))

	expectedRemote := &net.TCPAddr{IP: net.ParseIP("203.0.113.1"), Port: 5555}
	expectedLocal := &net.TCPAddr{IP: net.ParseIP("198.51.100.1"), Port: 80}
	assert.Equal(t, expectedRemote, conn.RemoteAddr())
	assert.Equal(t, expectedLocal, conn.LocalAddr())
	assert.False(t, mock.closed)
}

func TestConn_Read_V1ProxyHeader_TCP6(t *testing.T) {
	data := []byte("PROXY TCP6 2001:db8::1 2001:db8::2 9000 443\r\npayload")
	origRemote := &net.TCPAddr{IP: net.ParseIP("fe80::1"), Port: 9999}
	origLocal := &net.TCPAddr{IP: net.ParseIP("fe80::2"), Port: 443}
	mock := newMockConn(data, origRemote, origLocal)

	conn := NewConn(mock, 0)
	buf := make([]byte, 7)
	n, err := conn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, 7, n)
	assert.Equal(t, "payload", string(buf))

	expectedRemote := &net.TCPAddr{IP: net.ParseIP("2001:db8::1"), Port: 9000}
	expectedLocal := &net.TCPAddr{IP: net.ParseIP("2001:db8::2"), Port: 443}
	assert.Equal(t, expectedRemote, conn.RemoteAddr())
	assert.Equal(t, expectedLocal, conn.LocalAddr())
}

func TestConn_Read_V1ProxyHeader_UNKNOWN_AcceptUnknown(t *testing.T) {
	data := []byte("PROXY UNKNOWN\r\nreal-data")
	origRemote := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1111}
	origLocal := &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222}
	mock := newMockConn(data, origRemote, origLocal)

	conn := NewConn(mock, 0)
	conn.acceptUnknown = true
	buf := make([]byte, 9)
	n, err := conn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, 9, n)
	assert.Equal(t, "real-data", string(buf))

	// For UNKNOWN, local/remote are swapped (from underlying conn)
	assert.Equal(t, origLocal, conn.RemoteAddr())
	assert.Equal(t, origRemote, conn.LocalAddr())
	assert.False(t, mock.closed)
}

func TestConn_Read_V1ProxyHeader_UNKNOWN_RejectUnknown(t *testing.T) {
	data := []byte("PROXY UNKNOWN\r\nshould-not-read")
	origRemote := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1111}
	origLocal := &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222}
	mock := newMockConn(data, origRemote, origLocal)

	conn := NewConn(mock, 0)
	conn.acceptUnknown = false
	buf := make([]byte, 16)
	_, err := conn.Read(buf)
	require.Error(t, err)
	_, ok := err.(*ErrBadHeader)
	assert.True(t, ok, "expected ErrBadHeader, got %T", err)
	assert.True(t, mock.closed)
}

func TestConn_Read_V1ProxyHeader_BadAddressType(t *testing.T) {
	data := []byte("PROXY UDP 1.2.3.4 5.6.7.8 10 20\r\nstuff")
	origRemote := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1111}
	origLocal := &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222}
	mock := newMockConn(data, origRemote, origLocal)

	conn := NewConn(mock, 0)
	buf := make([]byte, 5)
	_, err := conn.Read(buf)
	require.Error(t, err)
	_, ok := err.(*ErrBadAddressType)
	assert.True(t, ok, "expected ErrBadAddressType, got %T", err)
	assert.True(t, mock.closed)
}

func TestConn_Read_V1ProxyHeader_BadRemoteIP(t *testing.T) {
	data := []byte("PROXY TCP4 not-an-ip 192.0.2.1 80 80\r\nx")
	mock := newMockConn(data, &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1111}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222})
	conn := NewConn(mock, 0)
	buf := make([]byte, 1)
	_, err := conn.Read(buf)
	require.Error(t, err)
	_, ok := err.(*ErrBadRemote)
	assert.True(t, ok, "expected ErrBadRemote, got %T", err)
}

func TestConn_Read_V1ProxyHeader_BadPort(t *testing.T) {
	data := []byte("PROXY TCP4 192.0.2.1 192.0.2.2 badport 80\r\nx")
	mock := newMockConn(data, &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1111}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222})
	conn := NewConn(mock, 0)
	buf := make([]byte, 1)
	_, err := conn.Read(buf)
	require.Error(t, err)
	_, ok := err.(*ErrBadRemote)
	assert.True(t, ok, "expected ErrBadRemote, got %T", err)
}

func TestConn_Read_V1ProxyHeader_MissingParts(t *testing.T) {
	data := []byte("PROXY TCP4 1.2.3.4\r\nx")
	mock := newMockConn(data, &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1111}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222})
	conn := NewConn(mock, 0)
	buf := make([]byte, 1)
	_, err := conn.Read(buf)
	require.Error(t, err)
	_, ok := err.(*ErrBadHeader)
	assert.True(t, ok, "expected ErrBadHeader, got %T", err)
}

func TestConn_Read_V2ProxyHeader_LocalCommand(t *testing.T) {
	// Build V2 LOCAL header: prefix + \x20 (ver=2, cmd=LOCAL) + \x00 (fam=UNSPEC,proto=UNSPEC) + 00 00 (len=0)
	header := make([]byte, 0, 16+5)
	header = append(header, v2Prefix...)
	header = append(header, 0x20) // ver=2, cmd=LOCAL
	header = append(header, 0x00) // fam=UNSPEC, proto=UNSPEC
	var addrLen uint16 = 0
	lenBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBytes, addrLen)
	header = append(header, lenBytes...)
	header = append(header, []byte("actual-content")...)

	origRemote := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1111}
	origLocal := &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222}
	mock := newMockConn(header, origRemote, origLocal)

	conn := NewConn(mock, 0)
	buf := make([]byte, 14)
	n, err := conn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, 14, n)
	assert.Equal(t, "actual-content", string(buf))

	// LOCAL: local/remote are swapped
	assert.Equal(t, origLocal, conn.RemoteAddr())
	assert.Equal(t, origRemote, conn.LocalAddr())
}

func TestConn_Read_V2ProxyHeader_IPv4TCP(t *testing.T) {
	header := make([]byte, 0, 28)
	header = append(header, v2Prefix...)
	header = append(header, 0x21) // ver=2, cmd=PROXY
	header = append(header, 0x11) // fam=INET(1), proto=STREAM(1) -> TCP4
	var addrLen uint16 = 12
	lenBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBytes, addrLen)
	header = append(header, lenBytes...)

	// Remote IP: 203.0.113.50
	header = append(header, []byte{203, 0, 113, 50}...)
	// Local IP: 198.51.100.7
	header = append(header, []byte{198, 51, 100, 7}...)
	// Remote port: 12345 -> 0x3039
	var rport uint16 = 12345
	rpBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(rpBytes, rport)
	header = append(header, rpBytes...)
	// Local port: 8080 -> 0x1F90
	var lport uint16 = 8080
	lpBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(lpBytes, lport)
	header = append(header, lpBytes...)

	header = append(header, []byte("tcp4-payload")...)

	origRemote := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 9999}
	origLocal := &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 9998}
	mock := newMockConn(header, origRemote, origLocal)

	conn := NewConn(mock, 0)
	buf := make([]byte, 12)
	n, err := conn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, 12, n)
	assert.Equal(t, "tcp4-payload", string(buf))

	expectedRemote := &net.TCPAddr{IP: net.ParseIP("203.0.113.50"), Port: 12345}
	expectedLocal := &net.TCPAddr{IP: net.ParseIP("198.51.100.7"), Port: 8080}
	assert.Equal(t, expectedRemote, conn.RemoteAddr())
	assert.Equal(t, expectedLocal, conn.LocalAddr())
}

func TestConn_Read_V2ProxyHeader_IPv6UDP(t *testing.T) {
	header := make([]byte, 0, 12+1+1+2+36)
	header = append(header, v2Prefix...)
	header = append(header, 0x21) // ver=2, cmd=PROXY
	header = append(header, 0x22) // fam=INET6(2), proto=DGRAM(2) -> UDP6
	var addrLen uint16 = 36       // 16*2 + 2*2
	lenBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBytes, addrLen)
	header = append(header, lenBytes...)

	remoteIP := net.ParseIP("2001:db8:aaaa::1").To16()
	localIP := net.ParseIP("2001:db8:bbbb::2").To16()
	header = append(header, remoteIP...)
	header = append(header, localIP...)

	var rport uint16 = 5353
	var lport uint16 = 53
	rpBytes := make([]byte, 2)
	lpBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(rpBytes, rport)
	binary.BigEndian.PutUint16(lpBytes, lport)
	header = append(header, rpBytes...)
	header = append(header, lpBytes...)

	header = append(header, []byte("udp6data")...)

	origRemote := &net.UDPAddr{IP: net.ParseIP("fe80::1"), Port: 9}
	origLocal := &net.UDPAddr{IP: net.ParseIP("fe80::2"), Port: 9}
	mock := newMockConn(header, origRemote, origLocal)

	conn := NewConn(mock, 0)
	buf := make([]byte, 8)
	n, err := conn.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, 8, n)
	assert.Equal(t, "udp6data", string(buf))

	expectedRemote := &net.UDPAddr{IP: remoteIP, Port: 5353}
	expectedLocal := &net.UDPAddr{IP: localIP, Port: 53}
	assert.Equal(t, expectedRemote, conn.RemoteAddr())
	assert.Equal(t, expectedLocal, conn.LocalAddr())
}

func TestConn_Read_V2ProxyHeader_BadVersion(t *testing.T) {
	header := make([]byte, 0, 16)
	header = append(header, v2Prefix...)
	header = append(header, 0x31) // bad version: ver=3 instead of 2
	header = append(header, 0x11)
	lenBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBytes, 12)
	header = append(header, lenBytes...)

	mock := newMockConn(header, &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2})
	conn := NewConn(mock, 0)
	buf := make([]byte, 4)
	_, err := conn.Read(buf)
	require.Error(t, err)
	_, ok := err.(*ErrBadHeader)
	assert.True(t, ok, "expected ErrBadHeader for bad version, got %T", err)
}

func TestConn_Read_V2ProxyHeader_BadCommand(t *testing.T) {
	header := make([]byte, 0, 16)
	header = append(header, v2Prefix...)
	header = append(header, 0x2F) // ver=2, cmd=0xF (invalid)
	header = append(header, 0x11)
	lenBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBytes, 0)
	header = append(header, lenBytes...)

	mock := newMockConn(header, &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2})
	conn := NewConn(mock, 0)
	buf := make([]byte, 4)
	_, err := conn.Read(buf)
	require.Error(t, err)
	_, ok := err.(*ErrBadHeader)
	assert.True(t, ok, "expected ErrBadHeader for bad command, got %T", err)
}

func TestConn_Read_V2ProxyHeader_BadAddressFamily(t *testing.T) {
	header := make([]byte, 0, 16)
	header = append(header, v2Prefix...)
	header = append(header, 0x21) // ver=2, cmd=PROXY
	header = append(header, 0x41) // fam=4 (invalid > 0x3)
	lenBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBytes, 0)
	header = append(header, lenBytes...)

	mock := newMockConn(header, &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2})
	conn := NewConn(mock, 0)
	buf := make([]byte, 4)
	_, err := conn.Read(buf)
	require.Error(t, err)
	_, ok := err.(*ErrBadHeader)
	assert.True(t, ok, "expected ErrBadHeader for bad family, got %T", err)
}

func TestConn_Read_BadPrefix(t *testing.T) {
	data := []byte("GET / HTTP/1.1\r\nHost: example.com\r\n\r\n")
	mock := newMockConn(data, &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2})
	conn := NewConn(mock, 0)
	buf := make([]byte, 5)
	_, err := conn.Read(buf)
	require.Error(t, err)
	_, ok := err.(*ErrBadHeader)
	assert.True(t, ok, "expected ErrBadHeader, got %T", err)
}

func TestConn_OnceBehavior(t *testing.T) {
	data := []byte("PROXY TCP4 203.0.113.1 198.51.100.1 5555 80\r\nabcdef")
	mock := newMockConn(data, &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1111}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222})
	conn := NewConn(mock, 0)

	// First Read triggers header parse
	buf1 := make([]byte, 3)
	n1, err1 := conn.Read(buf1)
	require.NoError(t, err1)
	assert.Equal(t, 3, n1)
	assert.Equal(t, "abc", string(buf1))

	// Call RemoteAddr/LocalAddr multiple times - should use cached values
	ra1 := conn.RemoteAddr()
	ra2 := conn.RemoteAddr()
	la1 := conn.LocalAddr()
	la2 := conn.LocalAddr()
	assert.Equal(t, ra1, ra2)
	assert.Equal(t, la1, la2)

	// Second Read continues reading data after header
	buf2 := make([]byte, 3)
	n2, err2 := conn.Read(buf2)
	require.NoError(t, err2)
	assert.Equal(t, 3, n2)
	assert.Equal(t, "def", string(buf2))
}

func TestConn_Close(t *testing.T) {
	mock := newMockConn([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 1 2\r\nx"), &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2})
	conn := NewConn(mock, 0)
	err := conn.Close()
	require.NoError(t, err)
	assert.True(t, mock.closed)
}

func TestConn_SetDeadlines(t *testing.T) {
	mock := newMockConn([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 1 2\r\nx"), &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2})
	conn := NewConn(mock, 0)

	t1 := time.Now().Add(1 * time.Hour)
	require.NoError(t, conn.SetDeadline(t1))
	require.NoError(t, conn.SetReadDeadline(t1))
	require.NoError(t, conn.SetWriteDeadline(t1))
}

func TestConn_Write(t *testing.T) {
	data := []byte("PROXY TCP4 203.0.113.1 198.51.100.1 5555 80\r\nread-data")
	mock := newMockConn(data, &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 1111}, &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 2222})
	conn := NewConn(mock, 0)

	n, err := conn.Write([]byte("write-data"))
	require.NoError(t, err)
	assert.Equal(t, 10, n)

	// After write, RemoteAddr should be parsed from header
	expectedRemote := &net.TCPAddr{IP: net.ParseIP("203.0.113.1"), Port: 5555}
	assert.Equal(t, expectedRemote, conn.RemoteAddr())
}
