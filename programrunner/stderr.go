package programrunner

import (
	"os"
	"sync"
)

const maxCapturedStderr = 1024 * 1024

// capturedStderr passes the program's error output on, and keeps the end of it,
// which is where Go prints a panic.
type capturedStderr struct {
	mutex    sync.Mutex
	captured []byte
	hidden   bool
}

func (c *capturedStderr) Write(data []byte) (int, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.captured = append(c.captured, data...)
	if extra := len(c.captured) - maxCapturedStderr; extra > 0 {
		c.captured = c.captured[extra:]
	}
	if c.hidden {
		return len(data), nil
	}
	return os.Stderr.Write(data)
}

// hide stops passing the output on, so the stacks that Go prints for SIGQUIT
// only reach the runner.
func (c *capturedStderr) hide() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.captured = nil
	c.hidden = true
}

func (c *capturedStderr) String() string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return string(c.captured)
}

func (c *capturedStderr) isHidden() bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.hidden
}
