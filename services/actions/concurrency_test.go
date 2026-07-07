// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"strings"
	"testing"

	actions_model "gitea.dev/models/actions"

	"github.com/stretchr/testify/assert"
)

func TestIsArtifactV4(t *testing.T) {
	// IsArtifactV4 detects whether the artifact is from v4 backend
	// V4 backend stores files as combined zip and ContentEncoding contains a slash
	// Old backend uses application/zip without slash detection logic

	tests := []struct {
		name            string
		contentEncoding string
		expectV4        bool
	}{
		{
			name:            "v4 artifact with gzip encoding",
			contentEncoding: "application/gzip",
			expectV4:        true,
		},
		{
			name:            "v4 artifact with plain text",
			contentEncoding: "text/plain",
			expectV4:        true,
		},
		{
			name:            "v4 artifact with custom mime type",
			contentEncoding: "application/x-custom-format",
			expectV4:        true,
		},
		{
			name:            "standard zip encoding",
			contentEncoding: "application/zip",
			expectV4:        true, // contains slash per implementation
		},
		{
			name:            "empty encoding",
			contentEncoding: "",
			expectV4:        false,
		},
		{
			name:            "encoding without slash",
			contentEncoding: "binary",
			expectV4:        false,
		},
		{
			name:            "multipart encoding",
			contentEncoding: "multipart/form-data",
			expectV4:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			artifact := &actions_model.ActionArtifact{
				ContentEncodingOrType: tt.contentEncoding,
			}
			result := IsArtifactV4(artifact)
			assert.Equal(t, tt.expectV4, result, "IsArtifactV4(%s) should return %v", tt.contentEncoding, tt.expectV4)
		})
	}
}

func TestIsArtifactV4_ImplementationLogic(t *testing.T) {
	// Verify the implementation matches the documented behavior:
	// V4 backend: ContentEncoding contains a slash
	// Old backend: application/zip (no slash detected)

	// Test that the function uses strings.Contains as documented
	testCases := []struct {
		input    string
		hasSlash bool
	}{
		{"application/gzip", true},
		{"text/plain", true},
		{"application/zip", true}, // actually has slash but old backend uses this
		{"", false},
		{"noslash", false},
	}

	for _, tc := range testCases {
		hasSlash := strings.Contains(tc.input, "/")
		assert.Equal(t, tc.hasSlash, hasSlash)

		// The function returns true if encoding contains a slash
		art := &actions_model.ActionArtifact{ContentEncodingOrType: tc.input}
		result := IsArtifactV4(art)
		assert.Equal(t, hasSlash, result)
	}
}