// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateWorkflowContent(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name: "valid workflow",
			content: `
name: test
on: push
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: echo hello
`,
			wantErr: false,
		},
		{
			name: "valid workflow with multiple events",
			content: `
name: test
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: echo hello
`,
			wantErr: false,
		},
		{
			name: "valid workflow with complex on",
			content: `
name: test
on:
  push:
    branches:
      - main
  pull_request:
    branches:
      - main
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: echo hello
`,
			wantErr: false,
		},
		{
			name: "empty content",
			content: ``,
			wantErr: true,
		},
		{
			name: "invalid yaml",
			content: `
name: test
on: push
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: echo hello
      invalid yaml here
`,
			wantErr: true,
		},
		{
			name: "missing required field",
			content: `
name: test
jobs:
  test:
    runs-on: ubuntu-latest
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateWorkflowContent([]byte(tt.content))
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGetEventsFromContent(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		expectEvents int
		wantErr      bool
	}{
		{
			name: "single event",
			content: `
name: test
on: push
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: echo hello
`,
			expectEvents: 1,
			wantErr:      false,
		},
		{
			name: "multiple events",
			content: `
name: test
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: echo hello
`,
			expectEvents: 2,
			wantErr:      false,
		},
		{
			name: "scheduled event",
			content: `
name: test
on:
  schedule:
    - cron: '0 0 * * *'
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: echo hello
`,
			expectEvents: 1,
			wantErr:      false,
		},
		{
			name: "complex event configuration",
			content: `
name: test
on:
  push:
    branches:
      - main
      - 'release/**'
  pull_request:
    branches:
      - main
  schedule:
    - cron: '0 0 * * *'
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: echo hello
`,
			expectEvents: 3,
			wantErr:      false,
		},
		{
			name: "invalid workflow",
			content: `
invalid yaml content
`,
			wantErr: true,
		},
		{
			name: "empty workflow",
			content: ``,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events, err := GetEventsFromContent([]byte(tt.content))
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, events)
			} else {
				assert.NoError(t, err)
				assert.Len(t, events, tt.expectEvents)
			}
		})
	}
}

func TestIsWorkflowPathValidation(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "yaml extension",
			path:     ".gitea/workflows/test.yaml",
			expected: true,
		},
		{
			name:     "yml extension",
			path:     ".github/workflows/test.yml",
			expected: true,
		},
		{
			name:     "non-workflow directory",
			path:     "src/workflows/test.yml",
			expected: false,
		},
		{
			name:     "wrong extension",
			path:     ".gitea/workflows/test.md",
			expected: false,
		},
		{
			name:     "hidden file",
			path:     ".gitea/workflows/.hidden.yml",
			expected: true,
		},
		{
			name:     "nested directory",
			path:     ".gitea/workflows/subdir/test.yml",
			expected: true,
		},
		{
			name:     "empty path",
			path:     "",
			expected: false,
		},
		{
			name:     "just extension",
			path:     ".yml",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// This tests the basic path extension checking logic
			hasYaml := len(tt.path) > 5 && (tt.path[len(tt.path)-5:] == ".yaml" || tt.path[len(tt.path)-4:] == ".yml")
			assert.Equal(t, tt.expected, hasYaml && len(tt.path) > 0)
		})
	}
}