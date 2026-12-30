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

func TestRun_SendsLinesAndChanges(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "solution/maze"

func walk(steps int) int {
	for i := 0; i < steps; i++ {
		maze.Move()
	}
	return steps
}

func turn() {
	turns := 0
	maze.TurnLeft()
	turns++
}

func main() {
	walked := walk(2)
	turn()
	walked += 1
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, []string{
		"program_started\t0",
		"@line_started\t19",
		"@line_started\t6",
		"@variable_changed\t6\tsteps\t2",
		"@variable_changed\t6\ti\t0",
		"@line_started\t7",
		"move\t7",
		"@line_started\t6",
		"@variable_changed\t6\ti\t1",
		"@line_started\t7",
		"move\t7",
		"@line_started\t6",
		"@variable_changed\t6\ti\t2",
		"@line_started\t9",
		"@variable_changed\t19\twalked\t2",
		"@line_started\t20",
		"@line_started\t13",
		"@variable_changed\t13\tturns\t0",
		"@line_started\t14",
		"turn_left\t14",
		"@line_started\t15",
		"@variable_changed\t15\tturns\t1",
		"@line_started\t21",
		"@variable_changed\t21\twalked\t3",
	}, run.lines[1:])
}

func TestRun_SendsTheLinesOfBranchesAndLoops(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func main() {
	for _, n := range []int{-1, 0, 2} {
		if n < 0 {
			n = 0
		} else if n == 0 {
			n = 1
		} else {
			switch {
			case n > 1:
				n = 3
			}
		}
	}
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, []string{"4", "5", "6", "4", "5", "7", "8", "4", "5", "7", "10", "12"}, lines(run))
	assert.Equal(t, [][]string{
		{"4", "n", "-1"}, {"6", "n", "0"},
		{"8", "n", "1"},
		{"4", "n", "2"}, {"12", "n", "3"},
	}, run.events("variable_changed"))
}

func TestRun_FunctionLiteralReportsTheVariablesItChanges(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func main() {
	total := 0
	add := func(by int) {
		total += by
	}
	add(5)
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, [][]string{
		{"4", "total", "0"},
		{"5", "add", "<func>"},
		{"6", "by", "5"},
		{"6", "total", "5"},
		{"8", "total", "5"},
	}, run.events("variable_changed"))
}

func TestRun_GotoReachesTheLineOfItsLabel(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "solution/maze"

func main() {
	goto end
end:
	maze.Move()
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, []string{"6", "8"}, lines(run))
}

func TestRun_SendsValuesAsText(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "errors"

type Robot struct {
	Name string
	X    int
}

type Direction int

func (d Direction) String() string {
	return "north"
}

func main() {
	text := "a\tb\\"
	ratio := 2.5
	ok := true
	list := []int{1, 2}
	ages := map[string]int{"b": 2, "a": 1}
	robot := &Robot{Name: "r", X: 1}
	facing := Direction(0)
	err := errors.New("stuck")
	var nothing *Robot
	long := strings(30)
	_, _, _, _, _, _, _, _, _, _ = text, ratio, ok, list, ages, robot, facing, err, nothing, long
}

func strings(n int) []string {
	words := []string{}
	for range n {
		words = append(words, "word")
	}
	return words
}
`)

	assert.Equal(t, 0, run.exitCode)
	values := map[string]string{}
	for _, event := range run.events("variable_changed") {
		values[event[1]] = event[2]
	}
	assert.Equal(t, `"a\tb\\"`, values["text"])
	assert.Equal(t, "2.5", values["ratio"])
	assert.Equal(t, "true", values["ok"])
	assert.Equal(t, "[1, 2]", values["list"])
	assert.Equal(t, `{"a": 1, "b": 2}`, values["ages"])
	assert.Equal(t, `&Robot{Name: "r", X: 1}`, values["robot"])
	assert.Equal(t, "north", values["facing"])
	assert.Equal(t, "stuck", values["err"])
	assert.Equal(t, "nil", values["nothing"])
	assert.Len(t, values["long"], 100)
	assert.True(t, strings.HasPrefix(values["long"], `["word", "word",`))
	// Formatting facing runs its String method, which sends no line.
	assert.NotContains(t, lines(run), "13")
}

func TestRun_StopsSendingLinesAfterTheLimit(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "solution/maze"

func main() {
	for i := 0; i < 20000; i++ {
		i += 0
	}
	maze.Move()
}
`)

	assert.Equal(t, 0, run.exitCode)
	assert.Len(t, run.events("line_started"), 10000)
	assert.Equal(t, [][]string{{"6"}}, run.events("lines_stopped"))
	assert.Equal(t, "move\t9", run.lines[len(run.lines)-1])
}

func TestRun_UnusedVariableStillStopsTheBuild(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func main() {
	steps := 0
}
`)

	assert.Equal(t, 1, run.exitCode)
	assert.Contains(t, run.stderr, "./main.go:4:2: declared and not used: steps")
}

func TestRun_UnusedResultOfAnImportStillStopsTheBuild(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

import "strings"

func main() {
	word := strings.ToUpper("a")
}
`)

	assert.Equal(t, 1, run.exitCode)
	assert.Contains(t, run.stderr, "./main.go:6:2: declared and not used: word")
}

func TestRun_CompileErrorKeepsItsLineAndColumn(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func main() {
	steps := 0
	steps = "two"
	println(steps)
}
`)

	assert.Equal(t, 1, run.exitCode)
	assert.Contains(t, run.stderr, "./main.go:5:10: cannot use \"two\"")
	assert.NotContains(t, run.stderr, "worldsTrace")
}

func TestRun_PanicKeepsItsLine(t *testing.T) {
	run := fakeCaller{}.runCode(t, `package main

func main() {
	var list []int
	_ = list[3]
}
`)

	assert.Equal(t, 2, run.exitCode)
	assert.Contains(t, run.stderr, "main.go:5")
}

func lines(run programRun) []string {
	lines := []string{}
	for _, event := range run.events("line_started") {
		lines = append(lines, event[0])
	}
	return lines
}

func TestRun_TracesEveryKindOfStatement(t *testing.T) {
	code, err := os.ReadFile(filepath.Join("testdata", "every_statement.go"))
	require.NoError(t, err)
	run := fakeCaller{}.runCode(t, string(code))

	assert.Equal(t, 0, run.exitCode)
	assert.Equal(t, []string{"program_started\t0", "move\t98", "move\t105"}, run.calls())
	assert.Contains(t, lines(run), "105")
}
