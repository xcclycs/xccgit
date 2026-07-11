// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"testing"

	actions_model "gitea.dev/models/actions"

	"github.com/stretchr/testify/assert"
)

func TestIsArtifactV4(t *testing.T) {
	tests := []struct {
		name     string
		artifact *actions_model.ActionArtifact
		expected bool
	}{
		{
			name: "v4 artifact with mime type containing slash",
			artifact: &actions_model.ActionArtifact{
				ContentEncodingOrType: "application/vnd.github.actions.v4+json",
			},
			expected: true,
		},
		{
			name: "v4 artifact with gzip encoding",
			artifact: &actions_model.ActionArtifact{
				ContentEncodingOrType: "application/gzip",
			},
			expected: true,
		},
		{
			name: "old backend artifact with application/zip",
			artifact: &actions_model.ActionArtifact{
				ContentEncodingOrType: "application/zip",
			},
			expected: true, // contains slash, so it's also v4 by this detection logic
		},
		{
			name: "old backend artifact with empty type",
			artifact: &actions_model.ActionArtifact{
				ContentEncodingOrType: "",
			},
			expected: false,
		},
		{
			name: "old backend artifact with no slash",
			artifact: &actions_model.ActionArtifact{
				ContentEncodingOrType: "binary",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsArtifactV4(tt.artifact)
			assert.Equal(t, tt.expected, result)
		})
	}
}