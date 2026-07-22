// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package git

import (
	"testing"

	"gitea.dev/modules/optional"
	"github.com/stretchr/testify/assert"
)

func TestParseLsTreeLine(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		expected *LsTreeEntry
		wantErr  bool
	}{
		{
			name: "blob with size",
			line: "100644 blob ea0d83c9081af9500ac9f804101b3fd0a5c293af    8218\tREADME.md",
			expected: &LsTreeEntry{
				ID:        MustIDFromString("ea0d83c9081af9500ac9f804101b3fd0a5c293af"),
				EntryMode: EntryModeBlob,
				Name:      "README.md",
				Size:      makeOptional(int64(8218)),
			},
			wantErr: false,
		},
		{
			name: "blob without size",
			line: "100644 blob ea0d83c9081af9500ac9f804101b3fd0a5c293af\tREADME.md",
			expected: &LsTreeEntry{
				ID:        MustIDFromString("ea0d83c9081af9500ac9f804101b3fd0a5c293af"),
				EntryMode: EntryModeBlob,
				Name:      "README.md",
				Size:      makeOptional(nil),
			},
			wantErr: false,
		},
		{
			name: "tree entry",
			line: "040000 tree 84b90550547016f73c5dd3f50dea662389e67b6d\tassets",
			expected: &LsTreeEntry{
				ID:        MustIDFromString("84b90550547016f73c5dd3f50dea662389e67b6d"),
				EntryMode: EntryModeTree,
				Name:      "assets",
				Size:      makeOptional(nil),
			},
			wantErr: false,
		},
		{
			name: "symlink",
			line: "120000 blob ea0d83c9081af9500ac9f804101b3fd0a5c293af\tlink",
			expected: &LsTreeEntry{
				ID:        MustIDFromString("ea0d83c9081af9500ac9f804101b3fd0a5c293af"),
				EntryMode: EntryModeSymlink,
				Name:      "link",
				Size:      makeOptional(nil),
			},
			wantErr: false,
		},
		{
			name: "executable",
			line: "100755 blob ea0d83c9081af9500ac9f804101b3fd0a5c293af\tscript.sh",
			expected: &LsTreeEntry{
				ID:        MustIDFromString("ea0d83c9081af9500ac9f804101b3fd0a5c293af"),
				EntryMode: EntryModeExec,
				Name:      "script.sh",
				Size:      makeOptional(nil),
			},
			wantErr: false,
		},
		{
			name: "quoted filename with spaces",
			line: "100644 blob ea0d83c9081af9500ac9f804101b3fd0a5c293af\t\"file with spaces.txt\"",
			expected: &LsTreeEntry{
				ID:        MustIDFromString("ea0d83c9081af9500ac9f804101b3fd0a5c293af"),
				EntryMode: EntryModeBlob,
				Name:      "file with spaces.txt",
				Size:      makeOptional(nil),
			},
			wantErr: false,
		},
		{
			name: "quoted filename with special chars",
			line: "100644 blob ea0d83c9081af9500ac9f804101b3fd0a5c293af\t\"file\\twith\\ttabs.txt\"",
			expected: &LsTreeEntry{
				ID:        MustIDFromString("ea0d83c9081af9500ac9f804101b3fd0a5c293af"),
				EntryMode: EntryModeBlob,
				Name:      "file\twith\ttabs.txt",
				Size:      makeOptional(nil),
			},
			wantErr: false,
		},
		{
			name:     "missing tab - invalid",
			line:     "100644 blob ea0d83c9081af9500ac9f804101b3fd0a5c293af README.md",
			wantErr:  true,
			expected: nil,
		},
		{
			name:     "invalid mode",
			line:     "999999 blob ea0d83c9081af9500ac9f804101b3fd0a5c293af\tREADME.md",
			wantErr:  true,
			expected: nil,
		},
		{
			name:     "invalid object ID",
			line:     "100644 blob not-a-valid-sha\tREADME.md",
			wantErr:  true,
			expected: nil,
		},
		{
			name:     "invalid quoted filename",
			line:     "100644 blob ea0d83c9081af9500ac9f804101b3fd0a5c293af\t\"invalid quote",
			wantErr:  true,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := parseLsTreeLine([]byte(tt.line))
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, entry)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, entry)
				assert.Equal(t, tt.expected.ID, entry.ID)
				assert.Equal(t, tt.expected.EntryMode, entry.EntryMode)
				assert.Equal(t, tt.expected.Name, entry.Name)
				// Check size if expected
				if tt.expected.Size.HasValue() {
					assert.True(t, entry.Size.HasValue())
					assert.Equal(t, tt.expected.Size.Value(), entry.Size.Value())
				}
			}
		})
	}
}

// Helper to create optional values
func makeOptional(v interface{}) optional.Option[int64] {
	if v == nil {
		return optional.None[int64]()
	}
	return optional.Some(v.(int64))
}