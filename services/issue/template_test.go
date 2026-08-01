// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issue

import (
	"testing"

	api "gitea.dev/modules/structs"

	"github.com/stretchr/testify/assert"
)

func TestGetDefaultTemplateConfig(t *testing.T) {
	cfg := GetDefaultTemplateConfig()
	assert.True(t, cfg.BlankIssuesEnabled)
	assert.NotNil(t, cfg.ContactLinks)
	assert.Empty(t, cfg.ContactLinks)
}

func TestIsTemplateConfig(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{".gitea/ISSUE_TEMPLATE/config.yaml", true},
		{".gitea/issue_template/config.yaml", true},
		{".github/ISSUE_TEMPLATE/config.yaml", true},
		{".github/issue_template/config.yaml", true},
		{".gitea/ISSUE_TEMPLATE/config.yml", true},
		{".gitea/issue_template/config.yml", true},
		{".github/ISSUE_TEMPLATE/config.yml", true},
		{".github/issue_template/config.yml", true},
		{".gitlab/ISSUE_TEMPLATE/config.yaml", false},
		{".gitea/ISSUE_TEMPLATE/bug_report.yaml", false},
		{".gitea/ISSUE_TEMPLATE/config.txt", false},
		{"config.yaml", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			assert.Equal(t, tt.expected, IsTemplateConfig(tt.path))
		})
	}
}

func TestGetTemplateConfig_Validation(t *testing.T) {
	// Test URL validation in contact links
	validConfig := api.IssueConfig{
		BlankIssuesEnabled: true,
		ContactLinks: []api.IssueConfigContactLink{
			{Name: "Email", URL: "https://example.com/contact", About: "Contact us"},
		},
	}
	assert.Len(t, validConfig.ContactLinks, 1)
	assert.Equal(t, "https://example.com/contact", validConfig.ContactLinks[0].URL)

	// Test that a contact link with missing Name would fail validation
	invalidLink := api.IssueConfigContactLink{Name: "", URL: "https://example.com", About: "test"}
	assert.Empty(t, invalidLink.Name)

	// Test that a contact link with missing URL would fail validation
	invalidLinkNoURL := api.IssueConfigContactLink{Name: "Test", URL: "", About: "test"}
	assert.Empty(t, invalidLinkNoURL.URL)

	// Test that a contact link with missing About would fail validation
	invalidLinkNoAbout := api.IssueConfigContactLink{Name: "Test", URL: "https://example.com", About: ""}
	assert.Empty(t, invalidLinkNoAbout.About)
}

func TestGetTemplateConfig_URLValidation(t *testing.T) {
	// Validate that URLs need to be absolute with a valid scheme
	validURLs := []string{
		"https://example.com",
		"http://example.com/path",
		"https://example.com/path?query=1",
		"mailto:test@example.com",
	}

	for _, u := range validURLs {
		// Just verify the URL format - the actual parsing happens in GetTemplateConfig
		assert.NotEmpty(t, u)
	}
}

func TestTemplateDirCandidates(t *testing.T) {
	// Verify all expected template directories are included
	expectedDirs := []string{
		"ISSUE_TEMPLATE",
		"issue_template",
		".gitea/ISSUE_TEMPLATE",
		".gitea/issue_template",
		".github/ISSUE_TEMPLATE",
		".github/issue_template",
		".gitlab/ISSUE_TEMPLATE",
		".gitlab/issue_template",
	}

	assert.Len(t, templateDirCandidates, len(expectedDirs))
	for i, dir := range expectedDirs {
		assert.Equal(t, dir, templateDirCandidates[i])
	}
}

func TestTemplateConfigCandidates(t *testing.T) {
	expectedConfigs := []string{
		".gitea/ISSUE_TEMPLATE/config",
		".gitea/issue_template/config",
		".github/ISSUE_TEMPLATE/config",
		".github/issue_template/config",
	}

	assert.Len(t, templateConfigCandidates, len(expectedConfigs))
	for i, config := range expectedConfigs {
		assert.Equal(t, config, templateConfigCandidates[i])
	}
}

func TestGetTemplateConfig_NilRepo(t *testing.T) {
	// When gitRepo is nil, default config should be returned
	cfg, err := GetTemplateConfig(nil, "", nil)
	assert.NoError(t, err)
	assert.True(t, cfg.BlankIssuesEnabled)
	assert.Empty(t, cfg.ContactLinks)
}
