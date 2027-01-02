//go:build !windows

package programrunner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_CompileErrorEvent(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "solution/maze"

func main() {
	maze.Move()
	jump()
	hop()
}
`)
	assert.Equal(t, 1, run.exitCode)
	assert.Empty(t, run.calls())
	assert.Contains(t, run.stderr, "./main.go:7:2: undefined: jump\n./main.go:8:2: undefined: hop")

	assert.Equal(t, [][]string{
		{"compile", "7", "", "undefined: jump", "file", "main.go", "start_column", "2", "raw", "./main.go:7:2: undefined: jump"},
		{"compile", "8", "", "undefined: hop", "file", "main.go", "start_column", "2", "raw", "./main.go:8:2: undefined: hop"},
	}, run.events("error_raised"))
	assert.Empty(t, run.events("error_frame_added"))
}

func TestRun_SyntaxErrorEvent(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "solution/maze"

func main() {
	if maze.CanMove() {
		maze.Move()
}
`)
	assert.Equal(t, 1, run.exitCode)

	assert.Equal(t, [][]string{
		{"syntax", "9", "", "unexpected EOF, expected }", "file", "main.go", "start_column", "1", "raw", "./main.go:9:1: syntax error: unexpected EOF, expected }"},
	}, run.events("error_raised"))
}

func TestRun_BuildErrorWithoutALine(t *testing.T) {
	input_dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(input_dir, "main.go"), []byte("package main\n\nfunc main() {\n}\n"), 0644))

	run := fakeCaller{}.run(t, input_dir)

	assert.Equal(t, 1, run.exitCode)

	errors := run.events("error_raised")
	require.Len(t, errors, 1)
	assert.Equal(t, []string{"compile", "", ""}, errors[0][:3])
	assert.Equal(t, strings.TrimSpace(run.stderr), errors[0][3])
	assert.Len(t, errors[0], 4)
}

func TestRun_PanicEvent(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "solution/maze"

func average(total int, count int) int {
	return total / count
}

func main() {
	maze.Move()
	average(10, 0)
	maze.Move()
}
`)
	assert.Equal(t, 2, run.exitCode)
	assert.Equal(t, []string{"program_started\t0", "move\t10"}, run.calls())
	assert.Equal(t, "@error_frame_added\t11\tmain.go\tmain", run.lines[len(run.lines)-1])

	errors := run.events("error_raised")
	require.Len(t, errors, 1)
	assert.Equal(t, []string{"runtime", "6", "panic", "runtime error: integer divide by zero", "file", "main.go", "raw"}, errors[0][:7])
	assert.Regexp(t, `^panic: runtime error: integer divide by zero\n`, errors[0][7])
	assert.Contains(t, run.stderr, errors[0][7])

	assert.Equal(t, [][]string{{"6", "main.go", "average"}, {"11", "main.go", "main"}}, run.events("error_frame_added"))
}

func TestRun_PanicOutsideTheStudentsFile(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "strings"

func main() {
	strings.Repeat("x", -1)
}
`)
	errors := run.events("error_raised")
	require.Len(t, errors, 1)
	assert.Equal(t, []string{"runtime", "6", "panic", "strings: negative Repeat count"}, errors[0][:4])
	assert.Equal(t, [][]string{{"6", "main.go", "main"}}, run.events("error_frame_added"))
}

func TestRun_FatalErrorEvent(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func main() {
	done := make(chan bool)
	<-done
}
`)
	assert.Equal(t, 2, run.exitCode)

	errors := run.events("error_raised")
	require.Len(t, errors, 1)
	assert.Equal(t, []string{"runtime", "5", "fatal error", "all goroutines are asleep - deadlock!"}, errors[0][:4])
}

func TestRun_ExitIsNotAnError(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import (
	"os"

	"solution/maze"
)

func main() {
	maze.Move()
	os.Exit(2)
}
`)
	assert.Equal(t, 2, run.exitCode)
	assert.Empty(t, run.events("error_raised"))
}

func TestRun_FailedCallIsNotAnError(t *testing.T) {
	caller := fakeCaller{replies: map[string][]string{"move": {"error\thit_wall"}}}
	run := caller.runCode(t, "")

	assert.Equal(t, 1, run.exitCode)
	assert.Empty(t, run.events("error_raised"))
}

func TestRun_TimeoutEvent(t *testing.T) {
	caller := fakeCaller{stopOn: "move"}
	run := caller.runCode(t, `package main

import "solution/maze"

func spin() {
	for {
	}
}

func main() {
	maze.Move()
	spin()
}
`)
	assert.Equal(t, 143, run.exitCode)
	assert.Empty(t, run.stderr)

	assert.Equal(t, [][]string{{"timeout", "6", "", "", "file", "main.go"}}, run.events("error_raised"))
	assert.Equal(t, [][]string{{"6", "main.go", "spin"}, {"12", "main.go", "main"}}, run.events("error_frame_added"))
}

func TestRun_TimeoutWhileWaitingForAReply(t *testing.T) {
	caller := fakeCaller{stopOn: "turn_left", unanswered: "turn_left"}
	run := caller.runCode(t, `package main

import "solution/maze"

func main() {
	maze.Move()
	for {
		maze.TurnLeft()
	}
}
`)

	assert.Equal(t, 143, run.exitCode)
	assert.Equal(t, []string{"program_started\t0", "move\t6", "turn_left\t8"}, run.calls())

	assert.Equal(t, [][]string{{"timeout", "8", "", "", "file", "main.go"}}, run.events("error_raised"))
	assert.Equal(t, [][]string{{"8", "main.go", "main"}}, run.events("error_frame_added"))
}
