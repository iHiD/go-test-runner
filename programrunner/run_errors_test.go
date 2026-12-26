//go:build !windows

package programrunner

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_CompileErrorEvent(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func main() {
	move()
	jump()
	hop()
}
`)

	assert.Equal(t, 1, run.exitCode)
	assert.Empty(t, run.calls())

	errors := run.events("error")
	require.Len(t, errors, 1)
	assert.Equal(t, 5, errors[0].Line)
	assert.Equal(t, "# solution\n./main.go:5:2: undefined: jump\n./main.go:6:2: undefined: hop", errors[0].Data["raw"])
	assert.Contains(t, run.stderr, errors[0].Data["raw"])
	delete(errors[0].Data, "raw")
	assertJSON(t, `{
		"kind": "compile",
		"message": "undefined: jump",
		"file": "main.go",
		"start_line": 5,
		"start_column": 2
	}`, errors[0].Data)
}

func TestRun_SyntaxErrorEvent(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func main() {
	if canMove() {
		move()
}
`)

	assert.Equal(t, 1, run.exitCode)

	errors := run.events("error")
	require.Len(t, errors, 1)
	assert.Equal(t, 7, errors[0].Line)
	delete(errors[0].Data, "raw")
	assertJSON(t, `{
		"kind": "syntax",
		"message": "unexpected EOF, expected }",
		"file": "main.go",
		"start_line": 7,
		"start_column": 1
	}`, errors[0].Data)
}

func TestRun_BuildErrorWithoutALine(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package maze

func Solve() {
}
`)

	assert.Equal(t, 1, run.exitCode)

	errors := run.events("error")
	require.Len(t, errors, 1)
	assert.Equal(t, 0, errors[0].Line)
	assert.Equal(t, "compile", errors[0].Data["kind"])
	assert.Equal(t, errors[0].Data["raw"], errors[0].Data["message"])
	assert.NotContains(t, errors[0].Data, "start_line")
}

func TestRun_PanicEvent(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func average(total int, count int) int {
	return total / count
}

func main() {
	move()
	average(10, 0)
	move()
}
`)

	assert.Equal(t, 2, run.exitCode)
	assert.Equal(t, []string{"program_started\t0", "move\t8"}, run.calls())
	assert.Regexp(t, `^@error\t4\t`, run.lines[len(run.lines)-1])

	errors := run.events("error")
	require.Len(t, errors, 1)
	assert.Equal(t, 4, errors[0].Line)
	assert.Regexp(t, `^panic: runtime error: integer divide by zero\n`, errors[0].Data["raw"])
	assert.Contains(t, run.stderr, errors[0].Data["raw"])
	delete(errors[0].Data, "raw")
	assertJSON(t, `{
		"kind": "runtime",
		"message": "runtime error: integer divide by zero",
		"type": "panic",
		"file": "main.go",
		"start_line": 4,
		"stack": [
			{"line": 4, "file": "main.go", "function": "average"},
			{"line": 9, "file": "main.go", "function": "main"}
		]
	}`, errors[0].Data)
}

func TestRun_PanicOutsideTheStudentsFile(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "strings"

func main() {
	strings.Repeat("x", -1)
}
`)

	errors := run.events("error")
	require.Len(t, errors, 1)
	assert.Equal(t, 6, errors[0].Line)
	assert.Equal(t, "strings: negative Repeat count", errors[0].Data["message"])
	assertJSON(t, `[{"line": 6, "file": "main.go", "function": "main"}]`, errors[0].Data["stack"])
}

func TestRun_FatalErrorEvent(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func main() {
	done := make(chan bool)
	<-done
}
`)

	assert.Equal(t, 2, run.exitCode)

	errors := run.events("error")
	require.Len(t, errors, 1)
	assert.Equal(t, 5, errors[0].Line)
	assert.Equal(t, "fatal error", errors[0].Data["type"])
	assert.Equal(t, "all goroutines are asleep - deadlock!", errors[0].Data["message"])
}

func TestRun_ExitIsNotAnError(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "os"

func main() {
	move()
	os.Exit(2)
}
`)

	assert.Equal(t, 2, run.exitCode)
	assert.Empty(t, run.events("error"))
}

func TestRun_FailedCallIsNotAnError(t *testing.T) {
	caller := fakeCaller{replies: map[string][]string{"move": {"error\thit_wall"}}}
	run := caller.runCode(t, "")

	assert.Equal(t, 1, run.exitCode)
	assert.Empty(t, run.events("error"))
}

func TestRun_TimeoutEvent(t *testing.T) {
	caller := fakeCaller{stopOn: "move"}
	run := caller.runCode(t, `package main

func spin() {
	for {
	}
}

func main() {
	move()
	spin()
}
`)

	assert.Equal(t, 143, run.exitCode)
	assert.Empty(t, run.stderr)

	errors := run.events("error")
	require.Len(t, errors, 1)
	assert.Equal(t, 4, errors[0].Line)
	assertJSON(t, `{
		"kind": "timeout",
		"message": "The program ran for too long and was stopped.",
		"file": "main.go",
		"start_line": 4,
		"stack": [
			{"line": 4, "file": "main.go", "function": "spin"},
			{"line": 10, "file": "main.go", "function": "main"}
		]
	}`, errors[0].Data)
}

func TestRun_TimeoutWhileWaitingForAReply(t *testing.T) {
	caller := fakeCaller{stopOn: "turn_left", unanswered: "turn_left"}
	run := caller.runCode(t, `package main

func main() {
	move()
	for {
		turnLeft()
	}
}
`)

	assert.Equal(t, 143, run.exitCode)
	assert.Equal(t, []string{"program_started\t0", "move\t4", "turn_left\t6"}, run.calls())

	errors := run.events("error")
	require.Len(t, errors, 1)
	assert.Equal(t, 6, errors[0].Line)
	assertJSON(t, `[{"line": 6, "file": "main.go", "function": "main"}]`, errors[0].Data["stack"])
}

func assertJSON(t *testing.T, expected string, actual any) {
	encoded, err := json.Marshal(actual)
	require.NoError(t, err)
	assert.JSONEq(t, expected, string(encoded))
}
