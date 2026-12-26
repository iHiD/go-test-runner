package programrunner

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTimeoutError(t *testing.T) {
	input_dir := filepath.Join(t.TempDir(), "solution")
	main_file := filepath.Join(input_dir, "main.go")
	tests := []struct {
		name     string
		output   string
		expected *programError
	}{
		{
			name: "main goroutine waiting for a reply",
			output: "SIGQUIT: quit\nPC=0x477f21 m=0 sigcode=0\n\n" +
				"goroutine 5 gp=0x4000003880 m=nil [GC worker (idle)]:\nruntime.gopark()\n\t/usr/local/go/src/runtime/proc.go:462 +0xbc\n\n" +
				"goroutine 1 gp=0x40000021c0 m=0 mp=0x54e2a0 [syscall]:\n" +
				"syscall.Syscall(0x0, 0x4, 0x400001a000)\n\t/usr/local/go/src/syscall/syscall_linux.go:73 +0x25 fp=0x4000111c50 sp=0x4000111c40 pc=0x477f25\n" +
				"main.execInterop({0x4b1e4f, 0x4}, {0x0, 0x0, 0x0})\n\t" + filepath.Join(input_dir, "interop.go") + ":30 +0x1c8 fp=0x4000111e80 sp=0x4000111d90 pc=0x4a0a58\n" +
				"main.move(...)\n\t" + filepath.Join(input_dir, "maze.go") + ":4\n" +
				"main.(*robot).step(0x0)\n\t" + main_file + ":9 +0x2c fp=0x4000111f30 sp=0x4000111f00 pc=0x4a0e2c\n" +
				"main.main()\n\t" + main_file + ":14 +0x2c fp=0x4000111f30 sp=0x4000111f00 pc=0x4a0e2c\n" +
				"runtime.main()\n\t/usr/local/go/src/runtime/proc.go:290 +0x2b4\n\n" +
				"goroutine 2 gp=0x4000002700 m=nil [force gc (idle)]:\n",
			expected: &programError{
				Kind:      kindTimeout,
				Message:   timeoutMessage,
				File:      "main.go",
				StartLine: 9,
				Stack: []stackFrame{
					{Line: 9, File: "main.go", Function: "(*robot).step"},
					{Line: 14, File: "main.go", Function: "main"},
				},
			},
		},
		{
			name: "main goroutine running on another thread",
			output: "SIGQUIT: quit\nPC=0x477f21 m=2 sigcode=0\n\n" +
				"goroutine 1 gp=0x40000021c0 m=0 mp=0x54e2a0 [running]:\n\tgoroutine running on other thread; stack unavailable\n\n",
			expected: &programError{Kind: kindTimeout, Message: timeoutMessage},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, timeoutError(tt.output, input_dir))
		})
	}
}
