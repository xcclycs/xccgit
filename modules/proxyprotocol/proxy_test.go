// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package proxyprotocol

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// makePipe returns a client+server net.Pipe pair and a wrapped Conn on the
// server side. The caller writes the proxy header (and optional body) to the
// client; reading from the wrapped Conn drives header parsing.
func makePipe(timeout time.Duration, acceptUnknown bool) (client net.Conn, wrapped *Conn) {
	var server net.Conn
	client, server = net.Pipe()
	wrapped = NewConn(server, timeout)
	wrapped.acceptUnknown = acceptUnknown
	return
}

// --- V1 tests ---

func TestV1TCPSuccess(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	header := "PROXY TCP4 192.0.2.10 203.0.113.20 5000 80\r\n"
	_, err := client.Write([]byte(header + "hello"))
	require.NoError(t, err)

	assert.Equal(t, "192.0.2.10:5000", wrapped.RemoteAddr().String())
	assert.Equal(t, "203.0.113.20:80", wrapped.LocalAddr().String())

	buf := make([]byte, 5)
	n, err := wrapped.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, 5, n)
	assert.Equal(t, "hello", string(buf))
}

func TestV1TCP6Success(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	header := "PROXY TCP6 2001:db8::1 2001:db8::2 1234 443\r\n"
	_, err := client.Write([]byte(header))
	require.NoError(t, err)

	remote := wrapped.RemoteAddr().(*net.TCPAddr)
	assert.True(t, remote.IP.Equal(net.ParseIP("2001:db8::1")))
	assert.Equal(t, 1234, remote.Port)

	local := wrapped.LocalAddr().(*net.TCPAddr)
	assert.True(t, local.IP.Equal(net.ParseIP("2001:db8::2")))
	assert.Equal(t, 443, local.Port)
}

func TestV1UnknownRejectedByDefault(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()
	defer client.Close()

	_, err := client.Write([]byte("PROXY UNKNOWN\r\n"))
	require.NoError(t, err)

	// Header parse fails -> underlying conn closed.
	_, err = wrapped.Read(make([]byte, 1))
	assert.Error(t, err)
}

func TestV1UnknownAccepted(t *testing.T) {
	client, wrapped := makePipe(0, true)
	defer wrapped.Close()

	_, err := client.Write([]byte("PROXY UNKNOWN\r\nbody"))
	require.NoError(t, err)

	// UNKNOWN accepted -> RemoteAddr/LocalAddr fall back to underlying
	assert.NotNil(t, wrapped.RemoteAddr())
	assert.NotNil(t, wrapped.LocalAddr())

	buf := make([]byte, 4)
	n, err := wrapped.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "body", string(buf[:n]))
}

func TestV1UnknownTooManyParts(t *testing.T) {
	client, wrapped := makePipe(0, true)
	defer wrapped.Close()

	// ACCEPT_UNKNOWN=true but we still check len(parts) for UNKNOWN
	_, err := client.Write([]byte("PROXY UNKNOWN extra\r\n"))
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	assert.Error(t, err)
}

func TestV1BadCRLF(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write([]byte("PROXY TCP4 1 2 3 4\n"))
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	assert.Error(t, err)
}

func TestV1BadAddressType(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write([]byte("PROXY UDP4 1.2.3.4 5.6.7.8 1 2\r\n"))
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
	var badType *ErrBadAddressType
	assert.ErrorAs(t, err, &badType)
	assert.Equal(t, "UDP4", badType.Address)
}

func TestV1BadRemoteIP(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write([]byte("PROXY TCP4 not.an.ip 5.6.7.8 1 2\r\n"))
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
	var bad *ErrBadRemote
	assert.ErrorAs(t, err, &bad)
	assert.Equal(t, "not.an.ip", bad.IP)
}

func TestV1BadLocalPort(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write([]byte("PROXY TCP4 1.2.3.4 5.6.7.8 1 bad\r\n"))
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
	var bad *ErrBadLocal
	assert.ErrorAs(t, err, &bad)
	assert.Equal(t, "bad", bad.Port)
}

func TestV1ShortHeader(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write([]byte("PROXY\r\n"))
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	assert.Error(t, err)
}

// --- V2 tests ---

// buildV2Header constructs a V2 proxy protocol header.
func buildV2Header(versionCmd byte, familyProto byte, addrLen uint16, addr []byte) []byte {
	var buf bytes.Buffer
	buf.Write(v2Prefix)
	buf.WriteByte(versionCmd)
	buf.WriteByte(familyProto)
	binary.Write(&buf, binary.BigEndian, addrLen)
	buf.Write(addr)
	return buf.Bytes()
}

func appendAddrIPPort(buf []byte, remoteIP []byte, localIP []byte, remotePort, localPort uint16) []byte {
	buf = append(buf, remoteIP...)
	buf = append(buf, localIP...)
	var tmp [2]byte
	binary.BigEndian.PutUint16(tmp[:], remotePort)
	buf = append(buf, tmp[:]...)
	binary.BigEndian.PutUint16(tmp[:], localPort)
	buf = append(buf, tmp[:]...)
	return buf
}

func TestV2PROXYAFInetTCP(t *testing.T) {
	remoteIP := net.ParseIP("10.0.0.1").To4()
	localIP := net.ParseIP("10.0.0.2").To4()
	var remotePort, localPort uint16 = 12345, 80

	addr := appendAddrIPPort(nil, remoteIP, localIP, remotePort, localPort)
	hdr := buildV2Header(0x21, 0x11, uint16(len(addr)), addr)

	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(append(hdr, []byte("payload")...))
	require.NoError(t, err)

	remote := wrapped.RemoteAddr().(*net.TCPAddr)
	assert.True(t, remote.IP.Equal(remoteIP))
	assert.Equal(t, int(remotePort), remote.Port)

	local := wrapped.LocalAddr().(*net.TCPAddr)
	assert.True(t, local.IP.Equal(localIP))
	assert.Equal(t, int(localPort), local.Port)

	buf := make([]byte, 7)
	n, err := wrapped.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "payload", string(buf[:n]))
}

func TestV2PROXYAFInet6UDP(t *testing.T) {
	remoteIP := net.ParseIP("2001:db8::1")
	localIP := net.ParseIP("2001:db8::2")
	var rp, lp uint16 = 9, 9999

	addr := appendAddrIPPort(nil, remoteIP, localIP, rp, lp)
	hdr := buildV2Header(0x21, 0x22, uint16(len(addr)), addr)

	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	remote := wrapped.RemoteAddr().(*net.UDPAddr)
	assert.True(t, remote.IP.Equal(remoteIP))
	assert.Equal(t, int(rp), remote.Port)

	local := wrapped.LocalAddr().(*net.UDPAddr)
	assert.True(t, local.IP.Equal(localIP))
	assert.Equal(t, int(lp), local.Port)
}

func TestV2LOCAL(t *testing.T) {
	hdr := buildV2Header(0x20, 0x00, 0, nil)

	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(append(hdr, []byte("body")...))
	require.NoError(t, err)

	// LOCAL: remote = conn.LocalAddr(), local = conn.RemoteAddr()
	// Also: body is still readable
	assert.NotNil(t, wrapped.RemoteAddr())
	assert.NotNil(t, wrapped.LocalAddr())

	buf := make([]byte, 4)
	n, err := wrapped.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "body", string(buf[:n]))
}

func TestV2UnknownFamilyRejected(t *testing.T) {
	// family=0x0 UNSPEC, acceptUnknown=false -> bad header
	hdr := buildV2Header(0x21, 0x01, 0, nil)
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
	var bad *ErrBadHeader
	assert.ErrorAs(t, err, &bad)
}

func TestV2UnknownFamilyAccepted(t *testing.T) {
	// family=0x0 UNSPEC, acceptUnknown=true -> discard addrLen bytes, use fallback
	hdr := buildV2Header(0x21, 0x01, 5, []byte("hello"))
	client, wrapped := makePipe(0, true)
	defer wrapped.Close()

	_, err := client.Write(append(hdr, []byte("body")...))
	require.NoError(t, err)

	// addr data discarded, fallback addresses used, then body readable
	buf := make([]byte, 4)
	n, err := wrapped.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "body", string(buf[:n]))
}

func TestV2BadVersion(t *testing.T) {
	hdr := buildV2Header(0x31, 0x11, 12, make([]byte, 12))
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
	var bad *ErrBadHeader
	assert.ErrorAs(t, err, &bad)
}

func TestV2BadCommand(t *testing.T) {
	hdr := buildV2Header(0x22, 0x11, 12, make([]byte, 12))
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
}

func TestV2BadFamilyHigh(t *testing.T) {
	hdr := buildV2Header(0x21, 0x41, 0, nil)
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
}

func TestV2BadProtoLow(t *testing.T) {
	hdr := buildV2Header(0x21, 0x13, 0, nil)
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
}

func TestV2InetWrongAddrLen(t *testing.T) {
	hdr := buildV2Header(0x21, 0x11, 11, make([]byte, 11))
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
}

func TestV2Inet6WrongAddrLen(t *testing.T) {
	hdr := buildV2Header(0x21, 0x21, 35, make([]byte, 35))
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
}

func TestV2UnixStream(t *testing.T) {
	remoteName := make([]byte, 108)
	localName := make([]byte, 108)
	copy(remoteName, "/tmp/remote.sock")
	copy(localName, "/tmp/local.sock")

	var addr []byte
	addr = append(addr, remoteName...)
	addr = append(addr, localName...)
	hdr := buildV2Header(0x21, 0x31, uint16(len(addr)), addr)

	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	remote := wrapped.RemoteAddr().(*net.UnixAddr)
	assert.Equal(t, "/tmp/remote.sock", remote.Name)
	assert.Equal(t, "unix", remote.Net)

	local := wrapped.LocalAddr().(*net.UnixAddr)
	assert.Equal(t, "/tmp/local.sock", local.Name)
}

func TestV2UnixDatagram(t *testing.T) {
	var addr []byte
	addr = append(addr, make([]byte, 108)...)
	addr = append(addr, make([]byte, 108)...)
	hdr := buildV2Header(0x21, 0x32, uint16(len(addr)), addr)

	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	remote := wrapped.RemoteAddr().(*net.UnixAddr)
	assert.Equal(t, "unixgram", remote.Net)
}

func TestV2UnixWrongAddrLen(t *testing.T) {
	var addr []byte
	addr = append(addr, make([]byte, 108)...)
	hdr := buildV2Header(0x21, 0x31, uint16(len(addr)), addr)
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write(hdr)
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	require.Error(t, err)
}

// --- bad header / no proxy header ---

func TestBadHeaderClosesConn(t *testing.T) {
	// Neither V1 nor V2 prefix -> bad header, conn closed.
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write([]byte("just regular data"))
	require.NoError(t, err)

	_, err = wrapped.Read(make([]byte, 1))
	assert.Error(t, err)
}

// --- Once semantics + multiple reads ---

func TestHeaderParsedOnce(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	header := "PROXY TCP4 1.1.1.1 2.2.2.2 11 22\r\n"
	_, err := client.Write([]byte(header + "abc"))
	require.NoError(t, err)

	for i := 0; i < 3; i++ {
		remote := wrapped.RemoteAddr().(*net.TCPAddr)
		assert.Equal(t, "1.1.1.1", remote.IP.String())
	}

	payload := make([]byte, 3)
	n, err := wrapped.Read(payload)
	require.NoError(t, err)
	assert.Equal(t, "abc", string(payload[:n]))
}

// --- Write / WriteTo / ReadFrom ---

func TestWriteAfterParse(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	_, err := client.Write([]byte("PROXY TCP4 1.1.1.1 2.2.2.2 11 22\r\n"))
	require.NoError(t, err)

	_ = wrapped.RemoteAddr()

	_, err = wrapped.Write([]byte("outbound"))
	require.NoError(t, err)

	buf := make([]byte, 8)
	_, err = client.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "outbound", string(buf))
}

func TestReadFrom(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	header := "PROXY TCP4 1.1.1.1 2.2.2.2 11 22\r\n"
	_, err := client.Write([]byte(header))
	require.NoError(t, err)

	src := bytes.NewBufferString("more-data")
	n, err := wrapped.ReadFrom(src)
	require.NoError(t, err)
	assert.Equal(t, int64(len("more-data")), n)

	buf := make([]byte, 9)
	_, err = client.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "more-data", string(buf))
}

func TestWriteTo(t *testing.T) {
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()

	header := "PROXY TCP4 1.1.1.1 2.2.2.2 11 22\r\n"
	_, err := client.Write([]byte(header + "payload"))
	require.NoError(t, err)

	dst := &bytes.Buffer{}
	n, err := wrapped.WriteTo(dst)
	require.NoError(t, err)
	assert.Equal(t, int64(len("payload")), n)
	assert.Equal(t, "payload", dst.String())
}

// --- Timeout ---

func TestProxyHeaderTimeout(t *testing.T) {
	client, wrapped := makePipe(50*time.Millisecond, false)
	defer wrapped.Close()
	defer client.Close()

	start := time.Now()
	_, err := wrapped.Read(make([]byte, 1))
	assert.Error(t, err)
	elapsed := time.Since(start)
	assert.GreaterOrEqual(t, elapsed, 40*time.Millisecond)
}

// --- err types satisfy error interface & target is correct ---

func TestErrorTypes(t *testing.T) {
	var badHeader error = &ErrBadHeader{Header: []byte("abc")}
	assert.Contains(t, badHeader.Error(), "Unexpected proxy header")

	var badAddrType error = &ErrBadAddressType{Address: "UDP4"}
	assert.Equal(t, "Unexpected proxy header address type: UDP4", badAddrType.Error())

	var badRemote error = &ErrBadRemote{IP: "x", Port: "y"}
	assert.Contains(t, badRemote.Error(), "Unexpected proxy header remote")

	var badLocal error = &ErrBadLocal{IP: "x", Port: "y"}
	assert.Contains(t, badLocal.Error(), "Unexpected proxy header local")
}

// --- Listener ---

type fakeListener struct {
	conns []net.Conn
	idx   int
}

func (f *fakeListener) Accept() (net.Conn, error) {
	if f.idx >= len(f.conns) {
		return nil, io.EOF
	}
	c := f.conns[f.idx]
	f.idx++
	return c, nil
}
func (f *fakeListener) Close() error { return nil }
func (f *fakeListener) Addr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0}
}

func TestListenerAcceptErrorPassthrough(t *testing.T) {
	l := &Listener{Listener: &fakeListener{}}
	_, err := l.Accept()
	require.Error(t, err)
	assert.True(t, errors.Is(err, io.EOF))
}

func TestListenerAcceptWrapsConn(t *testing.T) {
	c1, s1 := net.Pipe()
	defer c1.Close()
	defer s1.Close()

	l := &Listener{
		Listener:           &fakeListener{conns: []net.Conn{s1}},
		ProxyHeaderTimeout: 0,
		AcceptUnknown:      false,
	}

	_, err := c1.Write([]byte("PROXY TCP4 10.0.0.1 10.0.0.2 1234 80\r\n"))
	require.NoError(t, err)

	accepted, err := l.Accept()
	require.NoError(t, err)

	pc, ok := accepted.(*Conn)
	require.True(t, ok)

	remote := pc.RemoteAddr().(*net.TCPAddr)
	assert.Equal(t, "10.0.0.1", remote.IP.String())
	assert.Equal(t, 1234, remote.Port)

	assert.Equal(t, l.Addr().Network(), pc.LocalAddr().Network())
	assert.NoError(t, l.Close())
}

// --- WriteLocalHeader ---

func TestWriteLocalHeader(t *testing.T) {
	var buf bytes.Buffer
	err := WriteLocalHeader(&buf)
	require.NoError(t, err)

	// Must parse successfully as a V2 LOCAL
	client, wrapped := makePipe(0, false)
	defer wrapped.Close()
	_, err = client.Write(append(buf.Bytes(), []byte("body")...))
	require.NoError(t, err)

	assert.NotNil(t, wrapped.RemoteAddr())
	assert.NotNil(t, wrapped.LocalAddr())

	// LOCAL discards the v2 addr block entirely; only body should be readable
	b := make([]byte, 4)
	n, err := wrapped.Read(b)
	require.NoError(t, err)
	assert.Equal(t, "body", string(b[:n]))
}
