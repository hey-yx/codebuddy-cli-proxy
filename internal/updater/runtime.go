package updater

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"workbuddy2api-pure/internal/config"
)

const DefaultDockerUpgradeHint = "docker compose pull && docker compose up -d"

// RuntimeEnv describes where the binary runs and whether in-place self-update is permitted.
type RuntimeEnv struct {
	DeployMode        string `json:"deployMode"`
	ExePath           string `json:"-"`
	CanSelfUpdate     bool   `json:"canSelfUpdate"`
	SelfUpdateReason  string `json:"selfUpdateReason,omitempty"`
	DockerUpgradeHint string `json:"dockerUpgradeHint,omitempty"`
}

func resolveExePath(override string) string {
	p := strings.TrimSpace(override)
	if p == "" {
		if ex, err := os.Executable(); err == nil {
			p = ex
		}
	}
	if p == "" {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(p); err == nil && resolved != "" {
		return resolved
	}
	return p
}

func isRunningInContainer() bool {
	if v := strings.ToLower(config.Env("WBP_IN_DOCKER", "CCP_IN_DOCKER")); v == "1" || v == "true" || v == "yes" {
		return true
	}
	if strings.TrimSpace(os.Getenv("KUBERNETES_SERVICE_HOST")) != "" {
		return true
	}
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	for _, p := range []string{"/proc/1/cgroup", "/proc/self/mountinfo"} {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		lower := strings.ToLower(string(raw))
		if strings.Contains(lower, "docker") ||
			strings.Contains(lower, "containerd") ||
			strings.Contains(lower, "kubepods") ||
			strings.Contains(lower, "podman") {
			return true
		}
	}
	return false
}

func dirWritable(dir string) bool {
	if dir == "" {
		return false
	}
	f, err := os.CreateTemp(dir, ".wbp-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func isSupportedPlatform(goos, goarch string) bool {
	switch goos {
	case "linux", "darwin", "windows":
		return goarch == "amd64" || goarch == "arm64"
	default:
		return false
	}
}

// DetectRuntime inspects the process environment and binary path writability.
func DetectRuntime(exeOverride string) RuntimeEnv {
	exe := resolveExePath(exeOverride)
	env := RuntimeEnv{
		DeployMode:        "binary",
		ExePath:           exe,
		CanSelfUpdate:     true,
		DockerUpgradeHint: DefaultDockerUpgradeHint,
	}

	if isRunningInContainer() {
		env.DeployMode = "docker"
		env.CanSelfUpdate = false
		env.SelfUpdateReason = "docker_container"
		return env
	}

	if v := strings.ToLower(config.Env("WBP_DISABLE_SELF_UPDATE", "CCP_DISABLE_SELF_UPDATE")); v == "1" || v == "true" || v == "yes" {
		env.CanSelfUpdate = false
		env.SelfUpdateReason = "disabled_by_env"
		return env
	}

	if !isSupportedPlatform(runtime.GOOS, runtime.GOARCH) {
		env.CanSelfUpdate = false
		env.SelfUpdateReason = "unsupported_platform"
		return env
	}

	if exe == "" || !dirWritable(filepath.Dir(exe)) {
		env.CanSelfUpdate = false
		env.SelfUpdateReason = "readonly_binary"
		return env
	}

	return env
}

// CleanupBackup best-effort removes any stale <exePath>.bak left by a prior update.
func CleanupBackup(exeOverride string) {
	exe := resolveExePath(exeOverride)
	if exe == "" {
		return
	}
	_ = os.Remove(exe + ".bak")
}
