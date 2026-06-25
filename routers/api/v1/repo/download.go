// Copyright 2024 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package repo

import (
	"errors"
	"net/http"

	repo_model "gitea.dev/models/repo"
	"gitea.dev/modules/util"
	"gitea.dev/services/context"
	archiver_service "gitea.dev/services/repository/archiver"
)

func serveRepoArchive(ctx *context.APIContext, reqFileName string, paths []string) {
	aReq, err := archiver_service.NewRequest(ctx.Repo.Repository, ctx.Repo.GitRepo, reqFileName, paths)
	if err != nil {
		if errors.Is(err, util.ErrInvalidArgument) {
			ctx.APIError(http.StatusBadRequest, err)
		} else if errors.Is(err, util.ErrNotExist) {
			ctx.APIError(http.StatusNotFound, err)
		} else {
			ctx.APIErrorInternal(err)
		}
		return
	}
	err = archiver_service.ServeRepoArchive(ctx.Base, aReq)
	if err != nil {
		if errors.Is(err, util.ErrInvalidArgument) {
			ctx.APIError(http.StatusBadRequest, err)
		} else {
			ctx.APIErrorInternal(err)
		}
	}
}

// DownloadArchive is the GitHub-compatible endpoint to download repository archives
func DownloadArchive(ctx *context.APIContext) {
	// swagger:operation GET /repos/{owner}/{repo}/{ball_type}/{ref} repository downloadArchive
	// ---
	// summary: Download an archive of the repository
	// produces:
	// - application/octet-stream
	// parameters:
	// - name: owner
	//   in: path
	//   description: owner of the repo
	//   type: string
	//   required: true
	// - name: repo
	//   in: path
	//   description: name of the repository
	//   type: string
	//   required: true
	// - name: ball_type
	//   in: path
	//   description: archive type (tarball, zipball, bundle)
	//   type: string
	//   required: true
	// - name: ref
	//   in: path
	//   description: git reference (branch, tag, commit)
	//   type: string
	//   required: true
	// - name: path
	//   in: query
	//   description: filter the archive to only include files under the specified paths
	//   type: array
	//   items:
	//     type: string
	// responses:
	//   "200":
	//     description: archive content
	//   "400":
	//     "$ref": "#/responses/error"
	//   "404":
	//     "$ref": "#/responses/notFound"
	var tp repo_model.ArchiveType
	switch ballType := ctx.PathParam("ball_type"); ballType {
	case "tarball":
		tp = repo_model.ArchiveTarGz
	case "zipball":
		tp = repo_model.ArchiveZip
	case "bundle":
		tp = repo_model.ArchiveBundle
	default:
		ctx.APIError(http.StatusBadRequest, "Unknown archive type: "+ballType)
		return
	}
	serveRepoArchive(ctx, ctx.PathParam("*")+"."+tp.String(), ctx.FormStrings("path"))
}
