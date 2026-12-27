package maze

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

var interopCalls *os.File
var interopReplies *bufio.Reader

func init() {
	interopCalls, _ = os.OpenFile(os.Getenv("INTEROP_CALLS"), os.O_WRONLY, 0)
	replies, _ := os.Open(os.Getenv("INTEROP_REPLIES"))
	interopReplies = bufio.NewReader(replies)
	execInterop("program_started")
}

// Sends a function call down the calls pipe and returns its reply.
func execInterop(name string, args ...any) string {
	fields := []string{name, fmt.Sprint(callerLine())}
	for _, arg := range args {
		fields = append(fields, fieldEscaper.Replace(fmt.Sprint(arg)))
	}
	fmt.Fprintln(interopCalls, strings.Join(fields, "\t"))

	reply, _ := interopReplies.ReadString('\n')
	status, value, _ := strings.Cut(strings.TrimRight(reply, "\n"), "\t")
	if status != "ok" {
		os.Exit(1)
	}
	return fieldUnescaper.Replace(value)
}

// A field can't hold a tab or the end of a line, so both sides write them as \t, \n and \r.
var fieldEscaper = strings.NewReplacer("\\", `\\`, "\t", `\t`, "\n", `\n`, "\r", `\r`)
var fieldUnescaper = strings.NewReplacer(`\\`, "\\", `\t`, "\t", `\n`, "\n", `\r`, "\r")

func callerLine() int {
	pcs := make([]uintptr, 32)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	for {
		frame, more := frames.Next()
		if filepath.Base(frame.File) == "main.go" {
			return frame.Line
		}
		if !more {
			return 0
		}
	}
}
