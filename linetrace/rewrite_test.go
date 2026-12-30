package linetrace

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRewrite_PutsACallBeforeEachStatement(t *testing.T) {
	traced, pkg, err := Rewrite([]byte(`package main

func walk(steps int) {
	for i := 0; i < steps; i++ {
		move()
	}
}
`))

	require.NoError(t, err)
	assert.Equal(t, "main", pkg)
	assert.Equal(t, `package main

func walk(steps int) { worldsTrace := worldsTraceEnter();
	worldsTrace.Line(4, "steps", steps); for i := 0; worldsTrace.Loop(4, "steps", steps, "i", i) && (i < steps); i++ {
		worldsTrace.Line(5, "steps", steps, "i", i); move(); worldsTrace.Flush("steps", steps, "i", i)
	}; worldsTrace.Flush("steps", steps)
}
`, string(traced))
}

func TestRewrite_KeepsEveryLineWhereItWas(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "programrunner", "testdata", "every_statement.go"))
	require.NoError(t, err)

	traced, _, err := Rewrite(src)

	require.NoError(t, err)
	assert.Equal(t, bytes.Count(src, []byte("\n")), bytes.Count(traced, []byte("\n")))
}

func TestTracer_IsInTheStudentsPackage(t *testing.T) {
	assert.Contains(t, string(Tracer("main")), "\npackage main\n")
}

func TestRewrite_TellsEachPrintItsLine(t *testing.T) {
	traced, _, err := Rewrite([]byte(`package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println()
	fmt.Fprintf(os.Stdout, "%d", 1)
	p := fmt.Println
	_ = p
}
`))

	require.NoError(t, err)
	assert.Contains(t, string(traced), `fmt.Fprintln(worldsTraceStdout(9), )`)
	assert.Contains(t, string(traced), `fmt.Fprintf(worldsTraceWriter(10, os.Stdout), "%d", 1)`)
	assert.Contains(t, string(traced), `p := fmt.Println`)
}
