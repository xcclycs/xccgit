// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package nosql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToLevelDBURI(t *testing.T) {
	tests := []struct {
		name       string
		connection string
		wantScheme string
		wantPath   string
		wantQuery  string
	}{
		{
			name:       "valid leveldb URI",
			connection: "leveldb:///data/gitea/db",
			wantScheme: "leveldb",
			wantPath:   "/data/gitea/db",
		},
		{
			name:       "valid leveldb URI with options",
			connection: "leveldb:///data/gitea/db?compression=snappy",
			wantScheme: "leveldb",
			wantPath:   "/data/gitea/db",
			wantQuery:  "compression=snappy",
		},
		{
			name:       "plain path converts to leveldb URI",
			connection: "/data/gitea/db",
			wantScheme: "leveldb",
			wantPath:   "/data/gitea/db",
		},
		{
			name:       "relative path converts to leveldb URI",
			connection: "relative/path/to/db",
			wantScheme: "leveldb",
			wantPath:   "relative/path/to/db",
		},
		{
			name:       "other scheme converts to leveldb URI with path",
			connection: "http://example.com/db",
			wantScheme: "leveldb",
			wantPath:   "http://example.com/db",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToLevelDBURI(tt.connection)
			require.NotNil(t, got)
			assert.Equal(t, tt.wantScheme, got.Scheme)
			assert.Equal(t, tt.wantPath, got.Path)
			if tt.wantQuery != "" {
				assert.Equal(t, tt.wantQuery, got.RawQuery)
			}
		})
	}
}
