package programrunner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHasUnusedVariable(t *testing.T) {
	cases := map[string]struct {
		code   string
		unused bool
	}{
		"none": {`package main

func main() {
	steps := 0
	steps++
	println(steps)
}
`, false},
		"declared and never named": {`package main

func main() {
	steps := 0
}
`, true},
		"only assigned": {`package main

func main() {
	steps := 0
	steps = 1
}
`, true},
		"result of an imported function": {`package main

import "strings"

func main() {
	word := strings.ToUpper("a")
}
`, true},
		"of an imported type": {`package main

import "strings"

func main() {
	var b strings.Builder
}
`, true},
		"in a function literal": {`package main

func main() {
	f := func() {
		n := 1
	}
	f()
}
`, true},
		"assigned in a function literal": {`package main

func main() {
	n := 0
	func() { n = 1 }()
}
`, true},
		"in a range": {`package main

func main() {
	for i, n := range []int{1} {
		println(i)
	}
}
`, true},
		"in a type switch": {`package main

func main() {
	var x any = 1
	switch v := x.(type) {
	case int:
	}
}
`, true},
		"in a select": {`package main

func main() {
	ch := make(chan int, 1)
	ch <- 1
	select {
	case n := <-ch:
	}
}
`, true},
		"in the start of a loop": {`package main

func main() {
	for i := 0; ; {
		break
	}
}
`, true},
		"in the start of an if": {`package main

func main() {
	if n := 1; true {
	}
}
`, true},
		"in the start of a switch": {`package main

func main() {
	switch m := 2; {
	}
}
`, true},
		"used in a call to an imported function": {`package main

import (
	"fmt"
	"solution/maze"
)

func main() {
	steps := maze.Steps()
	fmt.Println(steps)
	var b maze.Board
	b.Move()
	maze.Turn(maze.Direction{Steps: steps})
}
`, false},
		"used by a function in another file": {`package main

func main() {
	steps := 2
	walk(steps)
}
`, false},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte(c.code), 0644))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "walk.go"), []byte("package main\n\nfunc walk(n int) { unused := n }\n"), 0644))
			assert.Equal(t, c.unused, hasUnusedVariable(dir))
		})
	}
}
