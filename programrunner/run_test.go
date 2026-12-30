//go:build !windows

package programrunner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_CallsReachTheCallerWithTheirLines(t *testing.T) {
	run := fakeCaller{}.runCode(t, "")

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, []string{"program_started\t0", "move\t6", "move\t7", "turn_left\t8", "move\t9"}, run.calls())
}

func TestRun_AnnouncesItsFeaturesFirst(t *testing.T) {
	run := fakeCaller{}.runCode(t, "")

	require.NotEmpty(t, run.lines)
	assert.Equal(t, "@launched\ttests.results_per_test\ttests.task_ids\tprograms.stdout\tprograms.structured_errors\tprograms.executed_lines\tprograms.stdout_per_line", run.lines[0])
}

func TestRun_RepliesReachTheProgram(t *testing.T) {
	caller := fakeCaller{replies: map[string][]string{"can_move": {"ok\ttrue", "ok\ttrue", "ok\tfalse"}}}
	run := caller.runCode(t, `package main

import (
	"fmt"

	"solution/maze"
)

func main() {
	for maze.CanMove() {
		maze.Move()
	}
	fmt.Println("Done")
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, []string{"program_started\t0", "can_move\t10", "move\t11", "can_move\t10", "move\t11", "can_move\t10"}, run.calls())
	assert.Equal(t, "Done\n", run.stdout)
}

func TestRun_FailedCallStopsTheProgram(t *testing.T) {
	caller := fakeCaller{replies: map[string][]string{"move": {"error\thit_wall"}}}
	run := caller.runCode(t, "")

	assert.Equal(t, 1, run.exitCode)
	assert.Equal(t, []string{"program_started\t0", "move\t6"}, run.calls())
}

func TestRun_ProgramThatNeverOpensThePipes(t *testing.T) {
	input_dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(input_dir, "go.mod"), []byte("module solution\n\ngo 1.26\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(input_dir, "main.go"), []byte(`package main

import "fmt"

func main() {
	fmt.Println("Hello")
}
`), 0644))

	run := fakeCaller{}.run(t, input_dir)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, "Hello\n", run.stdout)
	assert.Empty(t, run.calls())
}

func TestRun_ExitCode(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import (
	"os"

	"solution/maze"
)

func main() {
	maze.Move()
	os.Exit(3)
}
`)

	assert.Equal(t, 3, run.exitCode)
	assert.Equal(t, []string{"program_started\t0", "move\t10"}, run.calls())
}

func TestRun_CompileError(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func main() {
	jump()
}
`)

	assert.Equal(t, 1, run.exitCode)
	assert.Contains(t, run.stderr, "./main.go:4:2: undefined: jump")
	assert.Empty(t, run.calls())
}

func TestBuild_AnnouncesItsFeaturesAndLeavesTheProgram(t *testing.T) {
	input_dir := t.TempDir()
	require.NoError(t, os.CopyFS(input_dir, os.DirFS(filepath.Join("testdata", "maze"))))

	build := fakeCaller{}.start(t, buildProgramExe, input_dir)

	assert.Equal(t, 0, build.exitCode)
	assert.Equal(t, []string{"@launched\ttests.results_per_test\ttests.task_ids\tprograms.stdout\tprograms.structured_errors\tprograms.executed_lines\tprograms.stdout_per_line"}, build.lines)
	assert.FileExists(t, filepath.Join(input_dir, "program"))
}

func TestRun_OneBuildServesSeveralRuns(t *testing.T) {
	input_dir := t.TempDir()
	require.NoError(t, os.CopyFS(input_dir, os.DirFS(filepath.Join("testdata", "maze"))))
	require.Equal(t, 0, fakeCaller{}.start(t, buildProgramExe, input_dir).exitCode)
	require.NoError(t, os.Remove(filepath.Join(input_dir, "main.go")))

	for range 2 {
		run := fakeCaller{}.start(t, runProgramExe, input_dir)

		assert.Equal(t, 0, run.exitCode)
		assert.Equal(t, []string{"program_started\t0", "move\t6", "move\t7", "turn_left\t8", "move\t9"}, run.calls())
	}
}

func TestRun_ProgramThatWasNotBuilt(t *testing.T) {
	run := fakeCaller{}.start(t, runProgramExe, t.TempDir())

	assert.Equal(t, 1, run.exitCode)
	assert.Contains(t, run.stderr, "Run bin/build-program.sh first")
}

func TestRun_StoppedProgram(t *testing.T) {
	caller := fakeCaller{stopOn: "move"}
	run := caller.runCode(t, `package main

import "solution/maze"

func main() {
	maze.Move()
	for {
	}
}
`)

	assert.Equal(t, 143, run.exitCode)
	assert.Equal(t, []string{"program_started\t0", "move\t6"}, run.calls())
}
