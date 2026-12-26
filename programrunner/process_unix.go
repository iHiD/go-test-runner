//go:build !linux && !windows

package programrunner

import (
	"os/exec"
	"syscall"
)

// A caller that signals the runner's process group would stop the program before
// the runner could ask it where it was, so the program gets a group of its own.
func isolate(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}
