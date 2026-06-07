// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package setting

import (
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	ai_model "gitea.dev/models/ai"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/templates"
	"gitea.dev/modules/web"
	"gitea.dev/services/context"
	"gitea.dev/services/forms"
)

const (
	tplUserAI templates.TplName = "user/settings/ai"
)

// UserAI displays user AI settings page
func UserAI(ctx *context.Context) {
	ctx.Data["Title"] = ctx.Tr("settings.ai")
	ctx.Data["PageIsUserSettingsAI"] = true

	settings, err := ai_model.GetAPISettings(ctx, ctx.Doer.ID, 0)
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

	instances, err := ai_model.GetAIInstances(ctx, ctx.Doer.ID)
	if err != nil {
		ctx.ServerError("GetAIInstances", err)
		return
	}
	ctx.Data["AIInstances"] = instances

	ctx.HTML(http.StatusOK, tplUserAI)
}

// UserAISavePost saves user API setting
func UserAISavePost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AIAPISettingForm)

	s := &ai_model.APISetting{
		OwnerID:  ctx.Doer.ID,
		RepoID:   0,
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
		ctx.Flash.Info(ctx.Tr("settings.ai.saved"))
	}
	ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
}

// UserAIEditPost edits a user API setting
func UserAIEditPost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AIAPISettingForm)
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)

	s := &ai_model.APISetting{
		ID:       id,
		OwnerID:  ctx.Doer.ID,
		RepoID:   0,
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
		ctx.Flash.Info(ctx.Tr("settings.ai.saved"))
	}
	ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
}

// UserAIDeletePost deletes a user API setting
func UserAIDeletePost(ctx *context.Context) {
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)
	if err := ai_model.DeleteAPISetting(ctx, id); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("settings.ai.deleted"))
	}
	ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
}

// UserAIInstanceCreatePost creates a new AI instance
func UserAIInstanceCreatePost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AIInstanceForm)

	hostPort, err := AllocatePort()
	if err != nil {
		ctx.Flash.Error("Failed to allocate port: " + err.Error())
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	instance := &ai_model.AIInstance{
		UserID:        ctx.Doer.ID,
		Name:          form.Name,
		Image:         form.Image,
		RepoID:        form.RepoID,
		Branch:        form.Branch,
		ContainerPort: form.ContainerPort,
		HostPort:      hostPort,
		Status:        "starting",
		UsePreset:     form.UsePreset,
		PresetName:    form.PresetName,
		EnvVars:       form.EnvVars,
	}

	// If using preset, load preset configuration
	if form.UsePreset && form.PresetName != "" {
		preset, err := ai_model.GetAIPresetByName(ctx, form.PresetName)
		if err == nil {
			instance.Image = preset.Image
			instance.ContainerPort = preset.ContainerPort
			instance.EnvVars = preset.EnvVars
			instance.InstallCommands = preset.InstallCommands
			instance.StartCommand = preset.StartCommand
		}
	}

	// Default to ubuntu:latest if no image specified
	if instance.Image == "" {
		instance.Image = "ubuntu:latest"
	}

	// Start the Docker container
	containerID, err := startDockerContainer(instance)
	if err != nil {
		instance.Status = "error"
		_ = ai_model.SaveAIInstance(ctx, instance)
		ctx.Flash.Error("Failed to start container: " + err.Error())
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	instance.ContainerID = containerID
	instance.Status = "running"
	if err := ai_model.SaveAIInstance(ctx, instance); err != nil {
		ctx.Flash.Error(err.Error())
	} else {
		ctx.Flash.Info(ctx.Tr("settings.ai.instance_created"))
	}

	// Execute install commands if configured
	if instance.InstallCommands != "" {
		go func() {
			for _, cmd := range strings.Split(instance.InstallCommands, "\n") {
				cmd = strings.TrimSpace(cmd)
				if cmd == "" {
					continue
				}
				execInContainer(containerID, "sh", "-c", cmd)
			}
		}()
	}

	ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
}

// UserAIInstanceGitSyncPost syncs AI instance changes to Git
func UserAIInstanceGitSyncPost(ctx *context.Context) {
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)
	instance, err := ai_model.GetAIInstanceByID(ctx, id)
	if err != nil {
		ctx.Flash.Error(err.Error())
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	if instance.RepoID == 0 || instance.Branch == "" {
		ctx.Flash.Error(ctx.Tr("settings.ai.git_sync_no_repo"))
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	_, err = repo_model.GetRepositoryByID(ctx, instance.RepoID)
	if err != nil {
		ctx.Flash.Error("Repository not found: " + err.Error())
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	// Execute git commands inside the container
	cmds := []string{
		"git", "config", "--global", "user.email", "ai-agent@gitea.local",
	}
	execInContainer(instance.ContainerID, cmds...)
	cmds = []string{
		"git", "config", "--global", "user.name", "Gitea AI Agent",
	}
	execInContainer(instance.ContainerID, cmds...)
	cmds = []string{
		"sh", "-c", fmt.Sprintf("cd /workspace && git add -A && git commit -m 'AI agent sync' && git push origin %s || echo 'No changes to commit'", instance.Branch),
	}
	execInContainer(instance.ContainerID, cmds...)

	ctx.Flash.Info(ctx.Tr("settings.ai.git_sync_done"))
	ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
}

// UserAIInstanceStopPost stops a user's AI instance
func UserAIInstanceStopPost(ctx *context.Context) {
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)
	instance, err := ai_model.GetAIInstanceByID(ctx, id)
	if err != nil {
		ctx.Flash.Error(err.Error())
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	if instance.UserID != ctx.Doer.ID {
		ctx.Flash.Error("Permission denied")
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	if instance.ContainerID != "" {
		exec.Command("docker", "stop", instance.ContainerID).Run()
	}
	instance.Status = "stopped"
	ai_model.SaveAIInstance(ctx, instance)

	ctx.Flash.Info(ctx.Tr("settings.ai.instance_stopped"))
	ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
}

// UserAIInstanceDeletePost deletes a user's AI instance
func UserAIInstanceDeletePost(ctx *context.Context) {
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)
	instance, err := ai_model.GetAIInstanceByID(ctx, id)
	if err != nil {
		ctx.Flash.Error(err.Error())
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	if instance.UserID != ctx.Doer.ID {
		ctx.Flash.Error("Permission denied")
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	if instance.ContainerID != "" {
		exec.Command("docker", "rm", "-f", instance.ContainerID).Run()
	}
	ai_model.DeleteAIInstance(ctx, id)

	ctx.Flash.Info(ctx.Tr("settings.ai.instance_deleted"))
	ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
}

// startDockerContainer launches a Docker container for an AI instance
func startDockerContainer(instance *ai_model.AIInstance) (string, error) {
	args := []string{
		"run", "-d",
		"--name", instance.Name,
		"--restart", "unless-stopped",
		"-p", fmt.Sprintf("%d:%d", instance.HostPort, instance.ContainerPort),
		"-v", fmt.Sprintf("%s_workspace:/workspace", instance.Name),
	}

	if instance.EnvVars != "" {
		args = append(args, "-e", instance.EnvVars)
	}

	args = append(args, instance.Image)

	cmd := exec.Command("docker", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %w", string(output), err)
	}
	return strings.TrimSpace(string(output)), nil
}

func execInContainer(containerID string, args ...string) {
	cmdArgs := append([]string{"exec", containerID}, args...)
	cmd := exec.Command("docker", cmdArgs...)
	cmd.Run()
}

// AllocatePort finds an available port
func AllocatePort() (int, error) {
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

// UserAIInstanceTerminal opens a terminal in the container and runs the start command
func UserAIInstanceTerminal(ctx *context.Context) {
	id, _ := strconv.ParseInt(ctx.FormString("id"), 10, 64)
	instance, err := ai_model.GetAIInstanceByID(ctx, id)
	if err != nil {
		ctx.Flash.Error(err.Error())
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	if instance.UserID != ctx.Doer.ID {
		ctx.Flash.Error("Permission denied")
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	if instance.ContainerID == "" || instance.Status != "running" {
		ctx.Flash.Error("Instance is not running")
		ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
		return
	}

	// Run the start command in the container
	if instance.StartCommand != "" {
		execInContainer(instance.ContainerID, "sh", "-c", instance.StartCommand)
	}

	ctx.Flash.Info(ctx.Tr("user.settings.ai.terminal_started"))
	ctx.Redirect(setting.AppSubURL + "/user/settings/ai")
}

var _ = net.Listen