// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package admin

import (
	"bytes"
	"fmt"
	"math/rand"
	"net/http"
	"os/exec"
	"strings"
	"time"

	actions_model "gitea.dev/models/actions"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/templates"
	"gitea.dev/modules/web"
	"gitea.dev/services/context"
	"gitea.dev/services/forms"
)

const (
	tplRunnerDeploy templates.TplName = "admin/runner_deploy"
)

func RunnerDeploy(ctx *context.Context) {
	ctx.Data["Title"] = ctx.Tr("admin.runner_deploy")
	ctx.Data["PageIsAdminRunnerDeploy"] = true

	ctx.Data["AppURL"] = setting.AppURL
	ctx.Data["DefaultContainerName"] = fmt.Sprintf("xccgit-runner%010d", rand.New(rand.NewSource(time.Now().UnixNano())).Int63n(10000000000))
	ctx.Data["DefaultLabels"] = "Dockerfiles:docker://-self-hosted,ubuntu-latest:docker://-self-hosted,ubuntu-24.04:docker://-self-hosted,ubuntu-22.04:docker://-self-hosted"

	ctx.HTML(http.StatusOK, tplRunnerDeploy)
}

func RunnerDeployPost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.RunnerDeployForm)

	// Generate a global registration token
	token, err := actions_model.NewRunnerToken(ctx, 0, 0)
	if err != nil {
		ctx.ServerError("GenerateRunnerToken", err)
		return
	}

	instanceURL := strings.TrimRight(form.InstanceURL, "/")

	result := deployRunner(instanceURL, token.Token, form.ContainerName, form.Labels)

	ctx.Data["Title"] = ctx.Tr("admin.runner_deploy")
	ctx.Data["PageIsAdminRunnerDeploy"] = true
	ctx.Data["AppURL"] = setting.AppURL
	ctx.Data["DeployResult"] = result
	ctx.Data["DeploySuccess"] = result.Success
	ctx.Data["DeployCommand"] = buildDockerCommand(instanceURL, token.Token, form.ContainerName, form.Labels)

	ctx.HTML(http.StatusOK, tplRunnerDeploy)
}

// DeployResult contains the result of a runner deployment attempt
type DeployResult struct {
	Success bool
	Message string
	Docker  bool
}

func deployRunner(instanceURL, token, containerName, labels string) *DeployResult {
	// Check if Docker is available
	dockerPath, err := exec.LookPath("docker")
	if err != nil {
		return &DeployResult{
			Success: false,
			Message: "Docker is not installed. Please install Docker first, then run the following command:\n\n" + buildDockerCommand(instanceURL, token, containerName, labels),
			Docker:  false,
		}
	}

	// Stop and remove existing container with the same name
	stopCmd := exec.Command(dockerPath, "stop", containerName)
	_ = stopCmd.Run()

	rmCmd := exec.Command(dockerPath, "rm", containerName)
	_ = rmCmd.Run()

	// Build and run the docker command
	args := []string{
		"run", "-d",
		"--name", containerName,
		"--restart", "unless-stopped",
		"-e", "GITEA_INSTANCE_URL=" + instanceURL,
		"-e", "GITEA_RUNNER_REGISTRATION_TOKEN=" + token,
		"-e", "GITEA_RUNNER_LABELS=" + labels,
		"-v", "/var/run/docker.sock:/var/run/docker.sock",
		"gitea/runner:nightly",
	}

	var stdout, stderr bytes.Buffer
	cmd := exec.Command(dockerPath, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return &DeployResult{
			Success: false,
			Message: "Failed to start runner container:\n" + stderr.String() + "\n\nYou can run manually:\n" + buildDockerCommand(instanceURL, token, containerName, labels),
			Docker:  true,
		}
	}

	containerID := strings.TrimSpace(stdout.String())
	return &DeployResult{
		Success: true,
		Message: "Runner deployed successfully!\n\nContainer ID: " + containerID + "\nContainer Name: " + containerName + "\nInstance: " + instanceURL + "\nLabels: " + labels,
		Docker:  true,
	}
}

func buildDockerCommand(instanceURL, token, containerName, labels string) string {
	return "docker run -d \\\n" +
		"  --name " + containerName + " \\\n" +
		"  --restart unless-stopped \\\n" +
		"  -e GITEA_INSTANCE_URL=" + instanceURL + " \\\n" +
		"  -e GITEA_RUNNER_REGISTRATION_TOKEN=" + token + " \\\n" +
		"  -e GITEA_RUNNER_LABELS=" + labels + " \\\n" +
		"  -v /var/run/docker.sock:/var/run/docker.sock \\\n" +
		"  gitea/runner:nightly"
}
