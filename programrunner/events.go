package programrunner

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type events struct {
	calls   *os.File
	replies *os.File
}

// The caller waits for both pipes to be opened, and a program that
// never opens them would leave it waiting.
func openEvents() (*events, error) {
	calls, err := os.OpenFile(os.Getenv("INTEROP_CALLS"), os.O_WRONLY, 0)
	if err != nil {
		return nil, err
	}
	replies, err := os.Open(os.Getenv("INTEROP_REPLIES"))
	if err != nil {
		return nil, err
	}
	return &events{calls: calls, replies: replies}, nil
}

// record sends one event, which is a line of tab-separated fields.
func (e *events) record(name string, fields ...string) {
	line := "@" + name
	for _, field := range fields {
		line += "\t" + fieldEscaper.Replace(field)
	}
	_, _ = fmt.Fprintln(e.calls, line)
}

var fieldEscaper = strings.NewReplacer("\\", `\\`, "\t", `\t`, "\n", `\n`, "\r", `\r`)

// recordError sends the error and then one event for each entry of its stack.
func (e *events) recordError(programErr *programError) {
	fields := []string{programErr.Kind, lineField(programErr.StartLine), programErr.Type, programErr.Message}
	if programErr.File != "" {
		fields = append(fields, "file", programErr.File)
	}
	if programErr.StartColumn > 0 {
		fields = append(fields, "start_column", strconv.Itoa(programErr.StartColumn))
	}
	if programErr.Raw != "" {
		fields = append(fields, "raw", programErr.Raw)
	}
	e.record("error_raised", fields...)

	for _, frame := range programErr.Stack {
		e.record("error_frame_added", lineField(frame.Line), frame.File, frame.Function)
	}
}

func lineField(line int) string {
	if line == 0 {
		return ""
	}
	return strconv.Itoa(line)
}
