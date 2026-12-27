package programrunner

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/exercism/go-test-runner/linetrace"
)

// The lines of this file are traced.
const tracedFile = "main.go"

// buildTraced builds the program again with calls to the tracer before each statement, and
// replaces the program with it. The student's files stay as they are: go build reads the
// rewritten main.go and the tracer from an overlay. If the traced build fails, the program
// from the first build stays, and runs without sending its lines.
func buildTraced(input_dir string, program string) {
	input_dir, err := filepath.Abs(input_dir)
	if err != nil {
		return
	}
	src, err := os.ReadFile(filepath.Join(input_dir, tracedFile))
	if err != nil {
		return
	}
	traced, pkg, err := linetrace.Rewrite(src)
	if err != nil {
		return
	}

	dir, err := os.MkdirTemp("", "traced")
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	overlay := map[string]map[string]string{"Replace": {
		filepath.Join(input_dir, tracedFile):        filepath.Join(dir, tracedFile),
		filepath.Join(input_dir, "worlds_trace.go"): filepath.Join(dir, "worlds_trace.go"),
	}}
	overlayJSON, _ := json.Marshal(overlay)
	if os.WriteFile(filepath.Join(dir, tracedFile), traced, 0644) != nil ||
		os.WriteFile(filepath.Join(dir, "worlds_trace.go"), linetrace.Tracer(pkg), 0644) != nil ||
		os.WriteFile(filepath.Join(dir, "overlay.json"), overlayJSON, 0644) != nil {
		return
	}

	tracedProgram := program + ".traced"
	buildCmd := exec.Command("go", "build", "-overlay", filepath.Join(dir, "overlay.json"), "-o", tracedProgram, ".")
	buildCmd.Dir = input_dir
	if err := buildCmd.Run(); err != nil {
		_ = os.Remove(tracedProgram)
		return
	}
	_ = os.Rename(tracedProgram, program)
}
