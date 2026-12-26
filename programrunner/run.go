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

// Run builds the program in input_dir, runs it once and returns its exit code.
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

	build_dir, err := os.MkdirTemp("", "run-program")
	if err != nil {
		log.Fatalf("failed to create a directory for the build: %s", err)
	}
	defer func() { _ = os.RemoveAll(build_dir) }()

	program := filepath.Join(build_dir, "program")
	if output, exc := build(input_dir, program); exc != 0 {
		events.recordError(compileError(output))
		return exc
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
