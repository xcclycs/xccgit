// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// run_runner is a helper tool to automatically install Docker (if needed)
// and launch a Gitea Actions runner container with one click.
//
// Usage:
//
//	run_runner -instance <url> -token <token> [-name <name>] [-labels <labels>]
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func main() {
	instanceURL := flag.String("instance", "", "Gitea instance URL")
	token := flag.String("token", "", "Gitea runner registration token")
	containerName := flag.String("name", defaultContainerName(), "Docker container name")
	labels := flag.String("labels", "Dockerfiles:docker://-self-hosted,ubuntu-latest:docker://-self-hosted,ubuntu-24.04:docker://-self-hosted,ubuntu-22.04:docker://-self-hosted", "Runner labels")
	flag.Parse()

	if *instanceURL == "" || *token == "" {
		fmt.Fprintln(os.Stderr, "Error: -instance and -token are required")
		flag.Usage()
		os.Exit(1)
	}

	// Step 1: Check Docker
	if !dockerInstalled() {
		fmt.Println("[run_runner] Docker not found, attempting automatic installation...")
		if err := installDocker(); err != nil {
			fmt.Fprintf(os.Stderr, "[run_runner] Failed to install Docker: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("[run_runner] Docker installed successfully.")
	}

	// Step 2: Stop and remove existing container if exists
	stopContainer(*containerName)

	// Step 3: Pull latest runner image
	fmt.Println("[run_runner] Pulling gitea/runner:nightly image...")
	runCmd("docker", "pull", "gitea/runner:nightly")

	// Step 4: Start runner container
	fmt.Printf("[run_runner] Starting runner container '%s'...\n", *containerName)
	args := []string{
		"run", "-d",
		"--name", *containerName,
		"--restart", "unless-stopped",
		"-e", "GITEA_INSTANCE_URL=" + *instanceURL,
		"-e", "GITEA_RUNNER_REGISTRATION_TOKEN=" + *token,
		"-e", "GITEA_RUNNER_LABELS=" + *labels,
		"-v", "/var/run/docker.sock:/var/run/docker.sock",
		"gitea/runner:nightly",
	}
	runCmd("docker", args...)

	fmt.Printf("[run_runner] Runner '%s' started successfully.\n", *containerName)
	fmt.Printf("[run_runner] Instance: %s\n", *instanceURL)
	fmt.Printf("[run_runner] Labels: %s\n", *labels)
}

func dockerInstalled() bool {
	_, err := exec.LookPath("docker")
	return err == nil
}

func defaultContainerName() string {
	return fmt.Sprintf("xccgit-runner%010d", rand.New(rand.NewSource(time.Now().UnixNano())).Int63n(10000000000))
}

func installDocker() error {
	switch runtime.GOOS {
	case "linux":
		return installDockerLinux()
	case "darwin":
		return installDockerMacOS()
	default:
		return fmt.Errorf("automatic Docker installation is only supported on Linux (this platform: %s)", runtime.GOOS)
	}
}

func installDockerLinux() error {
	fmt.Println("[run_runner] Detecting Linux distribution...")

	// Try to detect package manager
	if _, err := exec.LookPath("apt-get"); err == nil {
		return installDockerApt()
	}
	if _, err := exec.LookPath("yum"); err == nil {
		return installDockerYum()
	}
	if _, err := exec.LookPath("dnf"); err == nil {
		return installDockerDnf()
	}

	// Fallback: try curl-based install
	fmt.Println("[run_runner] Trying official Docker install script...")
	cmd := exec.Command("sh", "-c", "curl -fsSL https://get.docker.com | sh")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Docker install script failed: %w", err)
	}

	// Start Docker service
	startDockerService()

	return nil
}

func installDockerApt() error {
	fmt.Println("[run_runner] Installing Docker via apt-get...")
	cmds := [][]string{
		{"apt-get", "update", "-y"},
		{"apt-get", "install", "-y", "ca-certificates", "curl"},
		{"sh", "-c", "install -m 0755 -d /etc/apt/keyrings"},
		{"sh", "-c", "curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc"},
		{"sh", "-c", "chmod a+r /etc/apt/keyrings/docker.asc"},
		{"sh", "-c", `echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" > /etc/apt/sources.list.d/docker.list`},
		{"apt-get", "update", "-y"},
		{"apt-get", "install", "-y", "docker-ce", "docker-ce-cli", "containerd.io", "docker-buildx-plugin", "docker-compose-plugin"},
	}
	return runCmds(cmds)
}

func installDockerYum() error {
	fmt.Println("[run_runner] Installing Docker via yum...")
	cmds := [][]string{
		{"yum", "install", "-y", "yum-utils"},
		{"yum-config-manager", "--add-repo", "https://download.docker.com/linux/centos/docker-ce.repo"},
		{"yum", "install", "-y", "docker-ce", "docker-ce-cli", "containerd.io", "docker-buildx-plugin", "docker-compose-plugin"},
	}
	return runCmds(cmds)
}

func installDockerDnf() error {
	fmt.Println("[run_runner] Installing Docker via dnf...")
	cmds := [][]string{
		{"dnf", "-y", "install", "dnf-plugins-core"},
		{"dnf", "config-manager", "--add-repo", "https://download.docker.com/linux/fedora/docker-ce.repo"},
		{"dnf", "install", "-y", "docker-ce", "docker-ce-cli", "containerd.io", "docker-buildx-plugin", "docker-compose-plugin"},
	}
	return runCmds(cmds)
}

func installDockerMacOS() error {
	fmt.Println("[run_runner] On macOS, please install Docker Desktop manually from https://www.docker.com/products/docker-desktop/")
	return fmt.Errorf("manual Docker installation required on macOS")
}

func startDockerService() {
	fmt.Println("[run_runner] Starting Docker service...")
	cmds := [][]string{
		{"systemctl", "start", "docker"},
		{"systemctl", "enable", "docker"},
	}
	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		_ = cmd.Run() // ignore errors (service may not use systemctl)
	}
}

func stopContainer(name string) {
	fmt.Printf("[run_runner] Checking for existing container '%s'...\n", name)
	// Check if container exists
	checkCmd := exec.Command("docker", "ps", "-a", "--filter", "name="+name, "--format", "{{.Names}}")
	output, _ := checkCmd.Output()
	if strings.TrimSpace(string(output)) == name {
		fmt.Printf("[run_runner] Stopping existing container '%s'...\n", name)
		runCmdOptional("docker", "stop", name)
		runCmdOptional("docker", "rm", name)
	}
}

func runCmd(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "[run_runner] Error running '%s %s': %v\n", name, strings.Join(args, " "), err)
		os.Exit(1)
	}
}

func runCmdOptional(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run()
}

func runCmds(cmds [][]string) error {
	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = bufio.NewReader(strings.NewReader(""))
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("command '%s' failed: %w", strings.Join(args, " "), err)
		}
	}
	return nil
}
