// Copyright 2019 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package files

import (
	"strings"
	"testing"

	"gitea.dev/models/unittest"
	api "gitea.dev/modules/structs"
	"gitea.dev/services/contexttest"

	_ "gitea.dev/models/actions"

	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	unittest.MainTest(m)
}

func TestGetContents(t *testing.T) {
	unittest.PrepareTestEnv(t)
	ctx, _ := contexttest.MockContext(t, "user2/repo1")
	ctx.SetPathParam("id", "1")
	contexttest.LoadRepo(t, ctx, 1)
	contexttest.LoadRepoCommit(t, ctx)
	contexttest.LoadUser(t, ctx, 2)
	contexttest.LoadGitRepo(t, ctx)

	// GetContentsOrList's behavior is fully tested in integration tests, so we don't need to test it here.

	t.Run("GetBlobBySHA", func(t *testing.T) {
		sha := "65f1bf27bc3bf70f64657658635e66094edbcb4d"
		ctx.SetPathParam("id", "1")
		ctx.SetPathParam("sha", sha)
		gbr, err := GetBlobBySHA(ctx.Repo.Repository, ctx.Repo.GitRepo, ctx.PathParam("sha"))
		expectedGBR := &api.GitBlobResponse{
			Content:  new("dHJlZSAyYTJmMWQ0NjcwNzI4YTJlMTAwNDllMzQ1YmQ3YTI3NjQ2OGJlYWI2CmF1dGhvciB1c2VyMSA8YWRkcmVzczFAZXhhbXBsZS5jb20+IDE0ODk5NTY0NzkgLTA0MDAKY29tbWl0dGVyIEV0aGFuIEtvZW5pZyA8ZXRoYW50a29lbmlnQGdtYWlsLmNvbT4gMTQ4OTk1NjQ3OSAtMDQwMAoKSW5pdGlhbCBjb21taXQK"),
			Encoding: new("base64"),
			URL:      "https://try.gitea.io/api/v1/repos/user2/repo1/git/blobs/65f1bf27bc3bf70f64657658635e66094edbcb4d",
			SHA:      "65f1bf27bc3bf70f64657658635e66094edbcb4d",
			Size:     180,
		}
		assert.NoError(t, err)
		assert.Equal(t, expectedGBR, gbr)
	})
}

func TestParsePossibleLfsPointerBuffer(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		expectOid   bool
		expectSize  bool
		oidValue    string
		sizeValue   int64
	}{
		{
			name:       "valid LFS pointer",
			content:    "version https://git-lfs.github.com/spec/v1\noid sha256:4d7a214614ab2935c943f9e0ff69d22eadbb8f1b5c926e1d6f7c5d7c5d7c5d7c\nsize 12345\n",
			expectOid:  true,
			expectSize: true,
			oidValue:   "4d7a214614ab2935c943f9e0ff69d22eadbb8f1b5c926e1d6f7c5d7c5d7c5d7c",
			sizeValue:  12345,
		},
		{
			name:       "invalid - missing prefix",
			content:    "oid sha256:4d7a214614ab2935c943f9e0ff69d22eadbb8f1b5c926e1d6f7c5d7c5d7c5d7c\nsize 12345\n",
			expectOid:  false,
			expectSize: false,
		},
		{
			name:       "invalid - missing oid",
			content:    "version https://git-lfs.github.com/spec/v1\nsize 12345\n",
			expectOid:  false,
			expectSize: false,
		},
		{
			name:       "invalid - malformed oid",
			content:    "version https://git-lfs.github.com/spec/v1\noid sha256:shortoid\nsize 12345\n",
			expectOid:  false,
			expectSize: false,
		},
		{
			name:       "empty content",
			content:    "",
			expectOid:  false,
			expectSize: false,
		},
		{
			name:       "regular file content",
			content:    "This is just a regular file\nwith some content\n",
			expectOid:  false,
			expectSize: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oid, size := parsePossibleLfsPointerBuffer(strings.NewReader(tt.content))

			if tt.expectOid {
				assert.NotNil(t, oid)
				assert.Equal(t, tt.oidValue, *oid)
			} else {
				assert.Nil(t, oid)
			}

			if tt.expectSize {
				assert.NotNil(t, size)
				assert.Equal(t, tt.sizeValue, *size)
			} else {
				assert.Nil(t, size)
			}
		})
	}
}
