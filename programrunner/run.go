package programrunner

import (
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
)

// The test results in results.json have version 3, which is results per test with task ids.
var features = featureList{
	Tests:    []string{"results_per_test", "task_ids"},
	Programs: []string{"stdout"},
}

type featureList struct {
	Tests    []string `json:"tests"`
	Programs []string `json:"programs"`
}

// Run builds the program in input_dir, runs it once and returns its exit code.
func Run(input_dir string) int {
	events, err := openEvents()
	if err != nil {
		log.Fatalf("failed to open the pipes: %s", err)
	}
	events.record("launched", 0, map[string]any{"features": features})

	build_dir, err := os.MkdirTemp("", "run-program")
	if err != nil {
		log.Fatalf("failed to create a directory for the build: %s", err)
	}
	defer func() { _ = os.RemoveAll(build_dir) }()

	program := filepath.Join(build_dir, "program")
	if exc := build(input_dir, program); exc != 0 {
		return exc
	}
	return run(input_dir, program)
}

func build(input_dir string, program string) int {
	goExe, err := exec.LookPath("go")
	if err != nil {
		log.Fatal("failed to find go executable: ", err)
	}

	buildCmd := exec.Command(goExe, "build", "-o", program, ".")
	buildCmd.Dir = input_dir
	buildCmd.Stdout = os.Stdout
	buildCmd.Stderr = os.Stderr

	if err := buildCmd.Run(); err != nil && buildCmd.ProcessState == nil {
		log.Fatalf("error: '%s' failed to start: %s", buildCmd.String(), err)
	}
	return exitCode(buildCmd.ProcessState)
}

func run(input_dir string, program string) int {
	programCmd := exec.Command(program)
	programCmd.Dir = input_dir
	programCmd.Stdin = os.Stdin
	programCmd.Stdout = os.Stdout
	programCmd.Stderr = os.Stderr

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)

	if err := programCmd.Start(); err != nil {
		log.Fatalf("failed to start the program: %s", err)
	}
	go func() {
		for sig := range signals {
			_ = programCmd.Process.Signal(sig)
		}
	}()

	_ = programCmd.Wait()
	return exitCode(programCmd.ProcessState)
}

func exitCode(state *os.ProcessState) int {
	if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}
	return state.ExitCode()
}
