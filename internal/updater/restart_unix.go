//go:build !windows

package updater

import "syscall"

// ExecRestart replaces the current process image in-place with exePath.
func ExecRestart(exePath string, args []string, env []string) error {
	if len(args) == 0 {
		args = []string{exePath}
	}
	return syscall.Exec(exePath, args, env)
}
