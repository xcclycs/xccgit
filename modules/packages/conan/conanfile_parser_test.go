// Copyright 2022 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package conan

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	name             = "ConanPackage"
	version          = "1.2"
	license          = "MIT"
	author           = "Gitea <info@gitea.io>"
	homepage         = "https://gitea.io/"
	url              = "https://gitea.com/"
	description      = "Description of ConanPackage"
	topic1           = "gitea"
	topic2           = "conan"
	contentConanfile = `from conans import ConanFile, CMake, tools

class ConanPackageConan(ConanFile):
    name = "` + name + `"
    version = "` + version + `"
    license = "` + license + `"
    author = "` + author + `"
    homepage = "` + homepage + `"
    url = "` + url + `"
    description = "` + description + `"
    topics = ("` + topic1 + `", "` + topic2 + `")
    settings = "os", "compiler", "build_type", "arch"
    options = {"shared": [True, False], "fPIC": [True, False]}
    default_options = {"shared": False, "fPIC": True}
    generators = "cmake"
`
)

func TestParseConanfile(t *testing.T) {
	metadata, err := ParseConanfile(strings.NewReader(contentConanfile))
	assert.NoError(t, err)
	assert.Equal(t, license, metadata.License)
	assert.Equal(t, author, metadata.Author)
	assert.Equal(t, homepage, metadata.ProjectURL)
	assert.Equal(t, url, metadata.RepositoryURL)
	assert.Equal(t, description, metadata.Description)
	assert.Equal(t, []string{topic1, topic2}, metadata.Keywords)
}

func TestParseConanfile_Empty(t *testing.T) {
	metadata, err := ParseConanfile(strings.NewReader(""))
	assert.NoError(t, err)
	assert.NotNil(t, metadata)
	assert.Empty(t, metadata.Author)
	assert.Empty(t, metadata.License)
	assert.Empty(t, metadata.ProjectURL)
	assert.Empty(t, metadata.RepositoryURL)
	assert.Empty(t, metadata.Description)
	assert.Nil(t, metadata.Keywords)
}

func TestParseConanfile_PartialFields(t *testing.T) {
	content := `from conans import ConanFile

class PackageConan(ConanFile):
    name = "MyPackage"
    description = "Only description here"
`
	metadata, err := ParseConanfile(strings.NewReader(content))
	assert.NoError(t, err)
	assert.Equal(t, "Only description here", metadata.Description)
	assert.Empty(t, metadata.Author)
	assert.Empty(t, metadata.License)
	assert.Nil(t, metadata.Keywords)
}

func TestParseConanfile_SingleTopic(t *testing.T) {
	content := `from conans import ConanFile

class PackageConan(ConanFile):
    topics = ("conan",)
`
	metadata, err := ParseConanfile(strings.NewReader(content))
	assert.NoError(t, err)
	assert.Equal(t, []string{"conan"}, metadata.Keywords)
}

func TestParseConanfile_LicenseWithQuotes(t *testing.T) {
	content := `from conans import ConanFile

class PackageConan(ConanFile):
    license = '"MIT"'
`
	metadata, err := ParseConanfile(strings.NewReader(content))
	assert.NoError(t, err)
	assert.Equal(t, "MIT", metadata.License)
}

func TestParseConanfile_LicenseWithDoubleQuotes(t *testing.T) {
	content := `from conans import ConanFile

class PackageConan(ConanFile):
    license = "'MIT'"
`
	metadata, _ := ParseConanfile(strings.NewReader(content))
	assert.Equal(t, "MIT", metadata.License)
}
