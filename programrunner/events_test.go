package programrunner

import (
	"bufio"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecord_EscapesEachField(t *testing.T) {
	reader, writer, err := os.Pipe()
	require.NoError(t, err)

	events := &events{calls: writer}
	events.record("stdout_written", "", "a\tb\nc\r\n", `C:\temp`)

	line, err := bufio.NewReader(reader).ReadString('\n')
	require.NoError(t, err)
	assert.Equal(t, "@stdout_written\t\t"+`a\tb\nc\r\n`+"\t"+`C:\\temp`+"\n", line)
}
