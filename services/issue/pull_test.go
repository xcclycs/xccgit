// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issue

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsCodeOwnerFile(t *testing.T) {
	tests := []struct {
		name     string
		expected bool
	}{
		{"CODEOWNERS", true},
		{"docs/CODEOWNERS", true},
		{".gitea/CODEOWNERS", true},
		{"codeowners", false},
		{"CODEOWNER", false},
		{"CONTRIBUTING.md", false},
		{"", false},
		{"CODEOWNERS/file.txt", false},
		{"docs/CODEOWNERS/extra", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, IsCodeOwnerFile(tt.name))
		})
	}
}

func TestPullRequestCodeOwnersReview_Logic(t *testing.T) {
	// Test that IsCodeOwnerFile correctly identifies all expected code owner file locations
	assert.True(t, IsCodeOwnerFile("CODEOWNERS"))
	assert.True(t, IsCodeOwnerFile("docs/CODEOWNERS"))
	assert.True(t, IsCodeOwnerFile(".gitea/CODEOWNERS"))

	// Verify the codeOwnerFiles list is correct
	assert.Len(t, codeOwnerFiles, 3)
	assert.Equal(t, "CODEOWNERS", codeOwnerFiles[0])
	assert.Equal(t, "docs/CODEOWNERS", codeOwnerFiles[1])
	assert.Equal(t, ".gitea/CODEOWNERS", codeOwnerFiles[2])
}
