// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsUsableName(t *testing.T) {
	tests := []struct {
		name             string
		reservedNames    []string
		reservedPatterns []string
		inputName        string
		wantErr          bool
		errType          interface{}
	}{
		{
			name:             "valid simple name",
			reservedNames:    []string{"admin", "user"},
			reservedPatterns: []string{"*.git", "*.atom"},
			inputName:        "myrepo",
			wantErr:          false,
		},
		{
			name:             "valid name with dash",
			reservedNames:    []string{},
			reservedPatterns: []string{},
			inputName:        "my-repo",
			wantErr:          false,
		},
		{
			name:             "valid name with underscore",
			reservedNames:    []string{},
			reservedPatterns: []string{},
			inputName:        "my_repo",
			wantErr:          false,
		},
		{
			name:             "valid name with numbers",
			reservedNames:    []string{},
			reservedPatterns: []string{},
			inputName:        "repo123",
			wantErr:          false,
		},
		{
			name:             "empty name",
			reservedNames:    []string{},
			reservedPatterns: []string{},
			inputName:        "",
			wantErr:          true,
		},
		{
			name:             "whitespace only name",
			reservedNames:    []string{},
			reservedPatterns: []string{},
			inputName:        "   ",
			wantErr:          true,
		},
		{
			name:             "reserved name exact match",
			reservedNames:    []string{"admin", "user"},
			reservedPatterns: []string{},
			inputName:        "admin",
			wantErr:          true,
			errType:          ErrNameReserved{},
		},
		{
			name:             "reserved name case insensitive",
			reservedNames:    []string{"Admin", "User"},
			reservedPatterns: []string{},
			inputName:        "ADMIN",
			wantErr:          true,
			errType:          ErrNameReserved{},
		},
		{
			name:             "reserved pattern suffix",
			reservedNames:    []string{},
			reservedPatterns: []string{"*.git"},
			inputName:        "myrepo.git",
			wantErr:          true,
			errType:          ErrNamePatternNotAllowed{},
		},
		{
			name:             "reserved pattern prefix",
			reservedNames:    []string{},
			reservedPatterns: []string{"config*"},
			inputName:        "config-dev",
			wantErr:          true,
			errType:          ErrNamePatternNotAllowed{},
		},
		{
			name:             "reserved pattern case insensitive",
			reservedNames:    []string{},
			reservedPatterns: []string{"*.GIT"},
			inputName:        "myrepo.git",
			wantErr:          true,
			errType:          ErrNamePatternNotAllowed{},
		},
		{
			name:             "valid name not matching patterns",
			reservedNames:    []string{},
			reservedPatterns: []string{"*.git", "*.atom"},
			inputName:        "myrepo.txt",
			wantErr:          false,
		},
		{
			name:             "name with leading/trailing spaces",
			reservedNames:    []string{"admin"},
			reservedPatterns: []string{},
			inputName:        " admin ",
			wantErr:          true,
			errType:          ErrNameReserved{},
		},
		{
			name:             "multiple patterns first matches",
			reservedNames:    []string{},
			reservedPatterns: []string{"*.git", "*.atom", "*.rss"},
			inputName:        "test.atom",
			wantErr:          true,
			errType:          ErrNamePatternNotAllowed{},
		},
		{
			name:             "multiple patterns last matches",
			reservedNames:    []string{},
			reservedPatterns: []string{"*.git", "*.atom", "*.rss"},
			inputName:        "test.rss",
			wantErr:          true,
			errType:          ErrNamePatternNotAllowed{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := IsUsableName(tt.reservedNames, tt.reservedPatterns, tt.inputName)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errType != nil {
					assert.IsType(t, tt.errType, err)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIsErrNameReserved(t *testing.T) {
	err := ErrNameReserved{Name: "test"}
	assert.True(t, IsErrNameReserved(err))
	assert.False(t, IsErrNameReserved(nil))
	assert.False(t, IsErrNameReserved(ErrNamePatternNotAllowed{Pattern: "test"}))
}

func TestIsErrNamePatternNotAllowed(t *testing.T) {
	err := ErrNamePatternNotAllowed{Pattern: "*.git"}
	assert.True(t, IsErrNamePatternNotAllowed(err))
	assert.False(t, IsErrNamePatternNotAllowed(nil))
	assert.False(t, IsErrNamePatternNotAllowed(ErrNameReserved{Name: "test"}))
}

func TestIsErrNameCharsNotAllowed(t *testing.T) {
	err := ErrNameCharsNotAllowed{Name: "test"}
	assert.True(t, IsErrNameCharsNotAllowed(err))
	assert.False(t, IsErrNameCharsNotAllowed(nil))
	assert.False(t, IsErrNameCharsNotAllowed(ErrNameReserved{Name: "test"}))
}

func TestErrNameReserved_Error(t *testing.T) {
	err := ErrNameReserved{Name: "admin"}
	assert.Equal(t, "name is reserved [name: admin]", err.Error())
}

func TestErrNamePatternNotAllowed_Error(t *testing.T) {
	err := ErrNamePatternNotAllowed{Pattern: "*.git"}
	assert.Equal(t, "name pattern is not allowed [pattern: *.git]", err.Error())
}

func TestErrNameCharsNotAllowed_Error(t *testing.T) {
	err := ErrNameCharsNotAllowed{Name: "test"}
	assert.Contains(t, err.Error(), "name is invalid")
	assert.Contains(t, err.Error(), "test")
}
