package programrunner

import (
	"encoding/json"
	"fmt"
	"os"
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

func (e *events) record(eventType string, line int, data any) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(e.calls, "@%s\t%d\t%s\n", eventType, line, encoded)
}

func (e *events) recordError(programErr *programError) {
	if programErr != nil {
		e.record("error", programErr.StartLine, programErr)
	}
}
