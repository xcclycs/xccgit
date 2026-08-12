// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package setting

import (
	"net/http"
	"strconv"

	ai_model "gitea.dev/models/ai"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/templates"
	"gitea.dev/modules/web"
	"gitea.dev/services/context"
	"gitea.dev/services/forms"
)

const (
	tplRepoAI templates.TplName = "repo/settings/ai"
)

// RepoAI displays repo AI settings page
func RepoAI(ctx *context.Context) {
	ctx.Data["Title"] = ctx.Tr("repo.settings.ai")
	ctx.Data["PageIsRepoSettingsAI"] = true

	settings, err := ai_model.GetAPISettings(ctx, 0, ctx.Repo.Repository.ID)
	if err != nil {
		ctx.ServerError("GetAPISettings", err)
		return
	}
	ctx.Data["AISettings"] = settings

	ctx.HTML(http.StatusOK, tplRepoAI)
}

// RepoAISavePost saves repo API setting
func RepoAISavePost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AIAPISettingForm)

	s := &ai_model.APISetting{
		OwnerID:  0,
		RepoID:   ctx.Repo.Repository.ID,
		Name:     form.Name,
		Provider: form.Provider,
		BaseURL:  form.BaseURL,
		APIKey:   form.APIKey,
		Model:    form.Model,
		Enabled:  form.Enabled,
		Priority: form.Priority,
	}

	if err := ai_model.SaveAPISetting(ctx, s); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("repo.settings.ai.saved"))
	}
	ctx.Redirect(setting.AppSubURL + "/" + ctx.Repo.Repository.FullName() + "/settings/ai")
}

// RepoAIEditPost edits a repo API setting
func RepoAIEditPost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AIAPISettingForm)
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)

	s := &ai_model.APISetting{
		ID:       id,
		OwnerID:  0,
		RepoID:   ctx.Repo.Repository.ID,
		Name:     form.Name,
		Provider: form.Provider,
		BaseURL:  form.BaseURL,
		APIKey:   form.APIKey,
		Model:    form.Model,
		Enabled:  form.Enabled,
		Priority: form.Priority,
	}

	if err := ai_model.SaveAPISetting(ctx, s); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("repo.settings.ai.saved"))
	}
	ctx.Redirect(setting.AppSubURL + "/" + ctx.Repo.Repository.FullName() + "/settings/ai")
}

// RepoAIDeletePost deletes a repo API setting
func RepoAIDeletePost(ctx *context.Context) {
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)
	if err := ai_model.DeleteAPISetting(ctx, id); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("repo.settings.ai.deleted"))
	}
	ctx.Redirect(setting.AppSubURL + "/" + ctx.Repo.Repository.FullName() + "/settings/ai")
}
