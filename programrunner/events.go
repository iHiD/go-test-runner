package programrunner

import (
	"fmt"
	"os"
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
