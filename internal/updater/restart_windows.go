//go:build windows

package updater

import (
	"os"
	"os/exec"
)

// ExecRestart spawns a replacement process inheriting stdio and environment.
// On Windows, the caller exits immediately after this returns nil.
func ExecRestart(exePath string, args []string, env []string) error {
	var cmdArgs []string
	if len(args) > 1 {
		cmdArgs = args[1:]
	}
	cmd := exec.Command(exePath, cmdArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = env
	return cmd.Start()
}
