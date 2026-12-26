//go:build !windows

package programrunner

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var buildProgramExe, runProgramExe string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "run-program-test")
	if err != nil {
		panic(err)
	}
	buildProgramExe = filepath.Join(dir, "build-program")
	runProgramExe = filepath.Join(dir, "run-program")
	for exe, pkg := range map[string]string{buildProgramExe: "../cmd/build-program", runProgramExe: "../cmd/run-program"} {
		output, err := exec.Command("go", "build", "-o", exe, pkg).CombinedOutput()
		if err != nil {
			panic(fmt.Sprintf("failed to build %s: %s %s", pkg, err, output))
		}
	}

	exc := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(exc)
}

// fakeCaller stands in for the caller of bin/build-program.sh and bin/run-program.sh:
// it makes the two pipes, builds the program, runs it, and answers each call as the test asks it to.
type fakeCaller struct {
	replies map[string][]string
	// stopOn names a call. The caller stops the program shortly after it answers that call.
	stopOn string
	// unanswered names a call that never gets a reply.
	unanswered string
}

type event struct {
	Type string
	Line int
	Data map[string]any
}

type programRun struct {
	lines    []string
	stdout   string
	stderr   string
	exitCode int
}

func (r programRun) calls() []string {
	calls := []string{}
	for _, line := range r.lines {
		if !strings.HasPrefix(line, "@") {
			calls = append(calls, line)
		}
	}
	return calls
}

func (r programRun) events(eventType string) []event {
	events := []event{}
	for _, line := range r.lines {
		fields := strings.SplitN(line, "\t", 3)
		if fields[0] != "@"+eventType {
			continue
		}
		e := event{Type: eventType}
		e.Line, _ = strconv.Atoi(fields[1])
		if len(fields) > 2 {
			_ = json.Unmarshal([]byte(fields[2]), &e.Data)
		}
		events = append(events, e)
	}
	return events
}

// runCode runs the maze program in testdata, with code in place of its main.go.
func (c fakeCaller) runCode(t *testing.T, code string) programRun {
	input_dir := t.TempDir()
	require.NoError(t, os.CopyFS(input_dir, os.DirFS(filepath.Join("testdata", "maze"))))
	if code != "" {
		require.NoError(t, os.WriteFile(filepath.Join(input_dir, "main.go"), []byte(code), 0644))
	}
	return c.run(t, input_dir)
}

// run builds the program in input_dir and, if that works, runs it once.
func (c fakeCaller) run(t *testing.T, input_dir string) programRun {
	if build := c.start(t, buildProgramExe, input_dir); build.exitCode != 0 {
		return build
	}
	return c.start(t, runProgramExe, input_dir)
}

func (c fakeCaller) start(t *testing.T, exe string, input_dir string) programRun {
	dir := t.TempDir()
	calls_path := filepath.Join(dir, "calls")
	replies_path := filepath.Join(dir, "replies")
	require.NoError(t, syscall.Mkfifo(calls_path, 0600))
	require.NoError(t, syscall.Mkfifo(replies_path, 0600))

	var stdout, stderr bytes.Buffer
	cmd := exec.Command(exe, input_dir)
	cmd.Env = append(os.Environ(), "INTEROP_CALLS="+calls_path, "INTEROP_REPLIES="+replies_path)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	require.NoError(t, cmd.Start())

	stop := func() { _ = cmd.Process.Signal(syscall.SIGTERM) }
	served := make(chan []string)
	go func() { served <- c.serve(calls_path, replies_path, stop) }()

	var lines []string
	select {
	case lines = <-served:
	case <-time.After(30 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("the program did not finish")
	}
	_ = cmd.Wait()

	return programRun{lines: lines, stdout: stdout.String(), stderr: stderr.String(), exitCode: cmd.ProcessState.ExitCode()}
}

func (c fakeCaller) serve(calls_path string, replies_path string, stop func()) []string {
	calls, err := os.Open(calls_path)
	if err != nil {
		return nil
	}
	defer func() { _ = calls.Close() }()
	replies, err := os.OpenFile(replies_path, os.O_WRONLY, 0)
	if err != nil {
		return nil
	}
	defer func() { _ = replies.Close() }()

	queues := map[string][]string{}
	for name, queue := range c.replies {
		queues[name] = queue
	}

	lines := []string{}
	scanner := bufio.NewScanner(calls)
	scanner.Buffer(nil, 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
		if strings.HasPrefix(line, "@") {
			continue
		}

		name, _, _ := strings.Cut(line, "\t")
		reply := "ok\t"
		if queue := queues[name]; len(queue) > 0 {
			reply = queue[0]
			if len(queue) > 1 {
				queues[name] = queue[1:]
			}
		}
		if name != c.unanswered {
			_, _ = fmt.Fprintln(replies, reply)
		}
		if name == c.stopOn {
			time.AfterFunc(300*time.Millisecond, stop)
		}
	}
	return lines
}
