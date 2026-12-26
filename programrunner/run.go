package programrunner

import (
	"bytes"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// The test results in results.json have version 3, which is results per test with task ids.
var features = featureList{
	Tests:    []string{"results_per_test", "task_ids"},
	Programs: []string{"stdout", "structured_errors"},
}

type featureList struct {
	Tests    []string `json:"tests"`
	Programs []string `json:"programs"`
}

// Go exits with this code after a panic or a fatal error.
const panicExitCode = 2

// A caller builds a program once and may run it many times, so the build
// leaves the program in input_dir, where each run finds it.
const programName = "program"

// Build builds the program in input_dir and returns the exit code of go build.
func Build(input_dir string) int {
	events, err := openEvents()
	if err != nil {
		log.Fatalf("failed to open the pipes: %s", err)
	}
	events.record("launched", 0, map[string]any{"features": features})

	output, exc := build(input_dir, filepath.Join(input_dir, programName))
	if exc != 0 {
		events.recordError(compileError(output))
	}
	return exc
}

// Run runs the program that Build left in input_dir once and returns its exit code.
func Run(input_dir string) int {
	events, err := openEvents()
	if err != nil {
		log.Fatalf("failed to open the pipes: %s", err)
	}
	events.record("launched", 0, map[string]any{"features": features})

	input_dir, err = filepath.Abs(input_dir)
	if err != nil {
		log.Fatalf("failed to find input_dir: %s", err)
	}
	program := filepath.Join(input_dir, programName)
	if _, err := os.Stat(program); err != nil {
		log.Fatalf("%s has no built program. Run bin/build-program.sh first.", input_dir)
	}
	return run(input_dir, program, events)
}

func build(input_dir string, program string) (string, int) {
	goExe, err := exec.LookPath("go")
	if err != nil {
		log.Fatal("failed to find go executable: ", err)
	}

	buildCmd := exec.Command(goExe, "build", "-o", program, ".")
	buildCmd.Dir = input_dir
	var output bytes.Buffer
	buildCmd.Stdout = io.MultiWriter(os.Stdout, &output)
	buildCmd.Stderr = io.MultiWriter(os.Stderr, &output)

	if err := buildCmd.Run(); err != nil && buildCmd.ProcessState == nil {
		log.Fatalf("error: '%s' failed to start: %s", buildCmd.String(), err)
	}
	return output.String(), exitCode(buildCmd.ProcessState)
}

func run(input_dir string, program string, events *events) int {
	stderr := &capturedStderr{}
	programCmd := exec.Command(program)
	programCmd.Dir = input_dir
	programCmd.Stdin = os.Stdin
	programCmd.Stdout = os.Stdout
	programCmd.Stderr = stderr
	programCmd.WaitDelay = time.Second
	isolate(programCmd)

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)

	if err := programCmd.Start(); err != nil {
		log.Fatalf("failed to start the program: %s", err)
	}
	// Go prints every goroutine's stack when a program receives SIGQUIT,
	// which shows where a stopped program was.
	go func() {
		for sig := range signals {
			if sig == syscall.SIGTERM {
				stderr.hide()
				sig = syscall.SIGQUIT
			}
			_ = programCmd.Process.Signal(sig)
		}
	}()

	_ = programCmd.Wait()
	exc := exitCode(programCmd.ProcessState)
	output := stderr.String()

	if stderr.isHidden() && strings.Contains(output, quitHeader) {
		events.recordError(timeoutError(output, input_dir))
		return 128 + int(syscall.SIGTERM)
	}
	if exc == panicExitCode {
		events.recordError(runtimeError(output, input_dir))
	}
	return exc
}

func exitCode(state *os.ProcessState) int {
	if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}
	return state.ExitCode()
}
