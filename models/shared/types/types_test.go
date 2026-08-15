// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package types

import (
	"testing"

	"gitea.dev/modules/translation"

	"github.com/stretchr/testify/assert"
)

func TestOwnerType_LocaleString(t *testing.T) {
	locale := translation.MockLocale{}

	tests := []struct {
		ownerType OwnerType
		expected  string
	}{
		{OwnerTypeSystemGlobal, "concept_system_global"},
		{OwnerTypeIndividual, "concept_user_individual"},
		{OwnerTypeRepository, "concept_code_repository"},
		{OwnerTypeOrganization, "concept_user_organization"},
		{OwnerType("unknown-type"), "unknown"},
		{OwnerType(""), "unknown"},
	}

	for _, tt := range tests {
		got := tt.ownerType.LocaleString(locale)
		assert.Equal(t, tt.expected, got, "OwnerType(%q).LocaleString()", tt.ownerType)
	}
}
