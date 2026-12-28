//go:build !windows

package programrunner

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRun_SendsEachPrintWithItsLine(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import (
	f "fmt"
	"os"
	"solution/maze"
)

func greet() string {
	f.Print("hi ")
	return "there"
}

func main() {
	defer f.Println("done")
	f.Println(greet())
	maze.Move()
	f.Printf("a\tb\\%d\n", 1)
	f.Println()
	f.Fprintln(os.Stdout, "to", "stdout")
	f.Fprintln(os.Stderr, "to stderr")
	words := []any{"x", "y"}
	f.Println(words...)
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, [][]string{
		{"10", "hi "},
		{"16", "there\n"},
		{"18", "a\tb\\1\n"},
		{"19", "\n"},
		{"20", "to stdout\n"},
		{"23", "x y\n"},
		{"15", "done\n"},
	}, run.events("stdout_written"))
	assert.Equal(t, "hi there\na\tb\\1\n\nto stdout\nx y\ndone\n", run.stdout)
	assert.Equal(t, "to stderr\n", run.stderr)
}

func TestRun_SendsPrintsInOrderWithLinesAndCalls(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import (
	"fmt"
	"solution/maze"
)

func main() {
	fmt.Println("before")
	maze.Move()
	fmt.Println("after")
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, []string{
		"program_started\t0",
		"@line_started\t9",
		"@stdout_written\t9\tbefore\\n",
		"@line_started\t10",
		"move\t10",
		"@line_started\t11",
		"@stdout_written\t11\tafter\\n",
	}, run.lines[1:])
}

func TestRun_SendsPrintsWithADotImport(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import . "fmt"

func main() {
	Println("dot")
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, [][]string{{"6", "dot\n"}}, run.events("stdout_written"))
}

func TestRun_SendsAMultiLinePrintWithItsStatementsLine(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "fmt"

func main() {
	fmt.Println(
		"one",
		"two",
	)
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, [][]string{{"6", "one two\n"}}, run.events("stdout_written"))
}

func TestRun_KeepsSendingPrintsAfterTheLineLimit(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "fmt"

func main() {
	for i := 0; i < 20000; i++ {
		i += 0
	}
	fmt.Println("end")
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, [][]string{{"6"}}, run.events("lines_stopped"))
	assert.Equal(t, [][]string{{"9", "end\n"}}, run.events("stdout_written"))
}

func TestRun_DropsWhatAStringMethodPrintsWhileTheTracerShowsAValue(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "fmt"

type Loud struct{}

func (Loud) String() string {
	fmt.Print("shown ")
	return "loud"
}

func main() {
	loud := Loud{}
	fmt.Println(loud)
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, [][]string{{"8", "shown "}, {"14", "loud\n"}}, run.events("stdout_written"))
	assert.Equal(t, "shown loud\n", run.stdout)
}
