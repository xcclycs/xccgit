// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package proxyprotocol

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrBadHeader_Error(t *testing.T) {
	tests := []struct {
		name   string
		header []byte
		want   string
	}{
		{
			name:   "nil header",
			header: nil,
			want:   "Unexpected proxy header: []",
		},
		{
			name:   "empty header",
			header: []byte{},
			want:   "Unexpected proxy header: []",
		},
		{
			name:   "simple header bytes",
			header: []byte{0x41, 0x42, 0x43},
			want:   "Unexpected proxy header: [65 66 67]",
		},
		{
			name:   "v1 prefix fragment",
			header: []byte("PROXY"),
			want:   "Unexpected proxy header: [80 82 79 88 89]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &ErrBadHeader{Header: tt.header}
			assert.Equal(t, tt.want, e.Error())
		})
	}
}

func TestErrBadAddressType_Error(t *testing.T) {
	tests := []struct {
		name    string
		address string
		want    string
	}{
		{
			name:    "empty address",
			address: "",
			want:    "Unexpected proxy header address type: ",
		},
		{
			name:    "unknown protocol",
			address: "UDP",
			want:    "Unexpected proxy header address type: UDP",
		},
		{
			name:    "TCP4 expected but different",
			address: "SCTP",
			want:    "Unexpected proxy header address type: SCTP",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &ErrBadAddressType{Address: tt.address}
			assert.Equal(t, tt.want, e.Error())
		})
	}
}

func TestErrBadRemote_Error(t *testing.T) {
	e := &ErrBadRemote{IP: "192.168.1.1", Port: "8080"}
	assert.Equal(t, "Unexpected proxy header remote IP and port: 192.168.1.1 8080", e.Error())

	e2 := &ErrBadRemote{IP: "bad-ip", Port: "bad-port"}
	assert.Equal(t, "Unexpected proxy header remote IP and port: bad-ip bad-port", e2.Error())
}

func TestErrBadLocal_Error(t *testing.T) {
	e := &ErrBadLocal{IP: "10.0.0.1", Port: "443"}
	assert.Equal(t, "Unexpected proxy header local IP and port: 10.0.0.1 443", e.Error())

	e2 := &ErrBadLocal{IP: "", Port: ""}
	assert.Equal(t, "Unexpected proxy header local IP and port:  ", e2.Error())
}
