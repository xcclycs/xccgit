// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cmd

import (
	"testing"

	"gitea.dev/models/perm"
	"gitea.dev/modules/git"

	"github.com/stretchr/testify/assert"
)

func TestGetAccessMode(t *testing.T) {
	testCases := []struct {
		name     string
		verb     string
		lfsVerb  string
		expected perm.AccessMode
	}{
		{"upload-pack", git.CmdVerbUploadPack, "", perm.AccessModeRead},
		{"upload-archive", git.CmdVerbUploadArchive, "", perm.AccessModeRead},
		{"receive-pack", git.CmdVerbReceivePack, "", perm.AccessModeWrite},
		{"git-lfs-authenticate upload", git.CmdVerbLfsAuthenticate, git.CmdSubVerbLfsUpload, perm.AccessModeWrite},
		{"git-lfs-authenticate download", git.CmdVerbLfsAuthenticate, git.CmdSubVerbLfsDownload, perm.AccessModeRead},
		{"git-lfs-transfer upload", git.CmdVerbLfsTransfer, git.CmdSubVerbLfsUpload, perm.AccessModeWrite},
		{"git-lfs-transfer download", git.CmdVerbLfsTransfer, git.CmdSubVerbLfsDownload, perm.AccessModeRead},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := getAccessMode(tc.verb, tc.lfsVerb)
			assert.Equal(t, tc.expected, result)
		})
	}
}