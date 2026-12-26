package programrunner

import (
	"os/exec"
	"runtime"
	"syscall"
)

// A caller that signals the runner's process group would stop the program before
// the runner could ask it where it was, so the program gets a group of its own.
// The kernel kills the program if the runner dies first. It does that when the
// thread that started the program ends, so the runner stays on that thread.
func isolate(cmd *exec.Cmd) {
	runtime.LockOSThread()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
}
