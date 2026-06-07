// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package admin

import (
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"os/exec"
	"strconv"
	"time"

	ai_model "gitea.dev/models/ai"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/templates"
	"gitea.dev/modules/web"
	"gitea.dev/services/context"
	"gitea.dev/services/forms"
)

const (
	tplAdminAI      templates.TplName = "admin/ai"
	tplAdminAIPreset templates.TplName = "admin/ai_preset"
)

// AdminAI displays the admin AI settings page
func AdminAI(ctx *context.Context) {
	ctx.Data["Title"] = ctx.Tr("admin.ai")
	ctx.Data["PageIsAdminAI"] = true

	settings, err := ai_model.GetAPISettings(ctx, 0, 0)
	if err != nil {
		ctx.ServerError("GetAPISettings", err)
		return
	}
	ctx.Data["AISettings"] = settings

	presets, err := ai_model.GetAIPresets(ctx)
	if err != nil {
		ctx.ServerError("GetAIPresets", err)
		return
	}
	ctx.Data["AIPresets"] = presets

	instances, err := ai_model.GetAllAIInstances(ctx)
	if err != nil {
		ctx.ServerError("GetAllAIInstances", err)
		return
	}
	ctx.Data["AIInstances"] = instances

	ctx.HTML(http.StatusOK, tplAdminAI)
}

// AdminAISavePost saves an API setting
func AdminAISavePost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AIAPISettingForm)

	apiSetting := &ai_model.APISetting{
		OwnerID:  0,
		RepoID:   0,
		Name:     form.Name,
		Provider: form.Provider,
		BaseURL:  form.BaseURL,
		APIKey:   form.APIKey,
		Model:    form.Model,
		Enabled:  form.Enabled,
		Priority: form.Priority,
	}

	// Check and save
	if err := saveAPISettingWithCheck(ctx, apiSetting); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("admin.ai.saved"))
	}

	ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
}

// AdminAIEditPost edits an existing API setting
func AdminAIEditPost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AIAPISettingForm)
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)

	apiSetting := &ai_model.APISetting{
		ID:       id,
		OwnerID:  0,
		RepoID:   0,
		Name:     form.Name,
		Provider: form.Provider,
		BaseURL:  form.BaseURL,
		APIKey:   form.APIKey,
		Model:    form.Model,
		Enabled:  form.Enabled,
		Priority: form.Priority,
	}

	if err := saveAPISettingWithCheck(ctx, apiSetting); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("admin.ai.saved"))
	}

	ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
}

// AdminAIDeletePost deletes an API setting
func AdminAIDeletePost(ctx *context.Context) {
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)
	if err := ai_model.DeleteAPISetting(ctx, id); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("admin.ai.deleted"))
	}
	ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
}

func saveAPISettingWithCheck(ctx *context.Context, s *ai_model.APISetting) error {
	// Try to validate the API key
	if err := s.Check(ctx); err != nil {
		return fmt.Errorf("API check failed: %w", err)
	}
	return ai_model.SaveAPISetting(ctx, s)
}

// AdminAIPresetPost saves a preset
func AdminAIPresetPost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AIPresetForm)

	preset := &ai_model.AIPreset{
		Name:            form.Name,
		Description:     form.Description,
		Image:           form.Image,
		ContainerPort:   form.ContainerPort,
		EnvVars:         form.EnvVars,
		InstallCommands: form.InstallCommands,
		StartCommand:    form.StartCommand,
	}

	if err := ai_model.SaveAIPreset(ctx, preset); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("admin.ai.preset_saved"))
	}
	ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
}

// AdminAIPresetDeletePost deletes a preset
func AdminAIPresetDeletePost(ctx *context.Context) {
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)
	if err := ai_model.DeleteAIPreset(ctx, id); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("admin.ai.preset_deleted"))
	}
	ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
}

// AdminAIInstanceStopPost stops an AI instance
func AdminAIInstanceStopPost(ctx *context.Context) {
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)
	instance, err := ai_model.GetAIInstanceByID(ctx, id)
	if err != nil {
		ctx.Flash.Error(err.Error())
		ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
		return
	}

	if instance.ContainerID != "" {
		exec.Command("docker", "stop", instance.ContainerID).Run()
	}
	instance.Status = "stopped"
	ai_model.SaveAIInstance(ctx, instance)

	ctx.Flash.Info(ctx.Tr("admin.ai.instance_stopped"))
	ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
}

// AdminAIInstanceDeletePost deletes an AI instance
func AdminAIInstanceDeletePost(ctx *context.Context) {
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)
	instance, err := ai_model.GetAIInstanceByID(ctx, id)
	if err != nil {
		ctx.Flash.Error(err.Error())
		ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
		return
	}

	if instance.ContainerID != "" {
		exec.Command("docker", "rm", "-f", instance.ContainerID).Run()
	}
	ai_model.DeleteAIInstance(ctx, id)

	ctx.Flash.Info(ctx.Tr("admin.ai.instance_deleted"))
	ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
}

// AdminAICleanupUnused deletes all non-running instances
func AdminAICleanupUnused(ctx *context.Context) {
	n, err := ai_model.DeleteStoppedAIInstances(ctx)
	if err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("admin.ai.cleanup_unused_done", n))
	}
	ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
}

// AdminAIStopAll stops all running instances
func AdminAIStopAll(ctx *context.Context) {
	instances, _ := ai_model.GetAllAIInstances(ctx)
	for _, inst := range instances {
		if inst.Status == "running" && inst.ContainerID != "" {
			exec.Command("docker", "stop", inst.ContainerID).Run()
		}
	}
	if err := ai_model.StopAllAIInstances(ctx); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("admin.ai.stop_all_done"))
	}
	ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
}

// AdminAICleanupAll deletes all AI instances
func AdminAICleanupAll(ctx *context.Context) {
	instances, _ := ai_model.GetAllAIInstances(ctx)
	for _, inst := range instances {
		if inst.ContainerID != "" {
			exec.Command("docker", "rm", "-f", inst.ContainerID).Run()
		}
	}
	n, err := ai_model.DeleteAllAIInstances(ctx)
	if err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("admin.ai.cleanup_all_done", n))
	}
	ctx.Redirect(setting.AppSubURL + "/-/admin/ai")
}

// AllocatePort finds an available port on the host
func AllocatePort() (int, error) {
	// Use a random port in the 30000-40000 range
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < 100; i++ {
		port := 30000 + rng.Intn(10000)
		ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
		if err == nil {
			ln.Close()
			return port, nil
		}
	}
	return 0, fmt.Errorf("no available port found")
}

