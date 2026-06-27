// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package dump

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrepareFileNameAndType(t *testing.T) {
	testCases := []struct {
		name         string
		argFile      string
		argType      string
		expectedFile string
		expectedType string
	}{
		{
			name:         "empty file and type",
			argFile:      "",
			argType:      "",
			expectedType: "zip",
		},
		{
			name:         "empty file with type",
			argFile:      "",
			argType:      "tar.gz",
			expectedType: "tar.gz",
		},
		{
			name:         "file with extension",
			argFile:      "dump.tar.gz",
			argType:      "",
			expectedFile: "dump.tar.gz",
			expectedType: "tar.gz",
		},
		{
			name:         "file without extension",
			argFile:      "dump",
			argType:      "",
			expectedFile: "dump",
			expectedType: "zip",
		},
		{
			name:         "file with type override",
			argFile:      "dump.tar",
			argType:      "zip",
			expectedFile: "dump.tar",
			expectedType: "zip",
		},
		{
			name:         "unsupported type",
			argFile:      "",
			argType:      "rar",
			expectedFile: "",
			expectedType: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			outFile, outType := PrepareFileNameAndType(tc.argFile, tc.argType)
			assert.Equal(t, tc.expectedType, outType)
			if tc.expectedFile != "" {
				assert.Equal(t, tc.expectedFile, outFile)
			}
		})
	}
}

func TestIsSubdir(t *testing.T) {
	testCases := []struct {
		name     string
		upper    string
		lower    string
		expected bool
		expectErr bool
	}{
		{
			name:     "same directory",
			upper:    "/home/user",
			lower:    "/home/user",
			expected: true,
			expectErr: false,
		},
		{
			name:     "direct subdirectory",
			upper:    "/home/user",
			lower:    "/home/user/documents",
			expected: true,
			expectErr: false,
		},
		{
			name:     "deep subdirectory",
			upper:    "/home/user",
			lower:    "/home/user/documents/reports",
			expected: true,
			expectErr: false,
		},
		{
			name:     "not a subdirectory",
			upper:    "/home/user",
			lower:    "/home/other",
			expected: false,
			expectErr: false,
		},
		{
			name:     "parent directory",
			upper:    "/home/user/documents",
			lower:    "/home/user",
			expected: false,
			expectErr: false,
		},
		{
			name:       "different paths on windows (skipped on non-windows)",
			upper:      "C:\\Users\\user",
			lower:      "C:\\Users\\other",
			expected:   false,
			expectErr:  false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := IsSubdir(tc.upper, tc.lower)
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, result)
			}
		})
	}
}

func TestNewDumper(t *testing.T) {
	testCases := []struct {
		name    string
		format  string
		expectErr bool
	}{
		{
			name:    "zip format",
			format:  "zip",
			expectErr: false,
		},
		{
			name:    "tar format",
			format:  "tar",
			expectErr: false,
		},
		{
			name:    "tar.gz format",
			format:  "tar.gz",
			expectErr: false,
		},
		{
			name:    "tar.xz format",
			format:  "tar.xz",
			expectErr: false,
		},
		{
			name:    "unsupported format",
			format:  "rar",
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			dumper, err := NewDumper(context.Background(), tc.format, &buf)
			if tc.expectErr {
				assert.Error(t, err)
				assert.Nil(t, dumper)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, dumper)
			}
		})
	}
}

func TestDumperAddFileByReader(t *testing.T) {
	var buf bytes.Buffer
	dumper, err := NewDumper(context.Background(), "zip", &buf)
	require.NoError(t, err)

	testContent := []byte("test content")
	fileInfo := &fakeFileInfo{name: "test.txt", size: int64(len(testContent))}

	err = dumper.AddFileByReader(bytes.NewReader(testContent), fileInfo, "test.txt")
	assert.NoError(t, err)

	err = dumper.Close()
	assert.NoError(t, err)

	assert.True(t, buf.Len() > 0)
}

type fakeFileInfo struct {
	name string
	size int64
}

func (f *fakeFileInfo) Name() string       { return f.name }
func (f *fakeFileInfo) Size() int64        { return f.size }
func (f *fakeFileInfo) Mode() os.FileMode  { return 0644 }
func (f *fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (f *fakeFileInfo) IsDir() bool        { return false }
func (f *fakeFileInfo) Sys() any           { return nil }