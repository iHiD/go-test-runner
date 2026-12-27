package programrunner

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	kindSyntax  = "syntax"
	kindCompile = "compile"
	kindRuntime = "runtime"
	kindTimeout = "timeout"

	entryFile    = "main.go"
	syntaxPrefix = "syntax error: "
	quitHeader   = "SIGQUIT: quit"
)

type programError struct {
	Kind        string
	Message     string
	Type        string
	File        string
	StartLine   int
	StartColumn int
	Stack       []stackFrame
	Raw         string
}

type stackFrame struct {
	Line     int
	File     string
	Function string
}

var (
	// ./main.go:4:2: undefined: jump
	compileErrorRegexp = regexp.MustCompile(`(?m)^(?:\./)?([^\s:]+\.go):(\d+)(?::(\d+))?: (.*(?:\n\t.*)*)$`)
	// panic: runtime error: integer divide by zero
	panicRegexp = regexp.MustCompile(`(?m)^(panic|fatal error): `)
	// goroutine 1 [running]:
	goroutineRegexp = regexp.MustCompile(`(?m)^goroutine \d+ .*\[.*\]:\n`)
	// goroutine 1 gp=0x4000002380 m=0 mp=0x4b2a40 [running]:
	mainGoroutineRegexp = regexp.MustCompile(`(?m)^goroutine 1 .*\[.*\]:\n`)
	// 	/solution/main.go:8 +0x1c
	frameFileRegexp = regexp.MustCompile(`^\t(.+):(\d+)(?: .*)?$`)
)

// compileErrors describes each error in the output of a failed `go build`.
func compileErrors(output string) []*programError {
	matches := compileErrorRegexp.FindAllStringSubmatch(output, -1)
	if matches == nil {
		return []*programError{{Kind: kindCompile, Message: strings.TrimSpace(output)}}
	}

	programErrs := []*programError{}
	for _, match := range matches {
		programErr := &programError{Kind: kindCompile, File: match[1], Message: match[4], Raw: match[0]}
		programErr.StartLine, _ = strconv.Atoi(match[2])
		programErr.StartColumn, _ = strconv.Atoi(match[3])
		if strings.HasPrefix(programErr.Message, syntaxPrefix) {
			programErr.Kind = kindSyntax
			programErr.Message = strings.TrimPrefix(programErr.Message, syntaxPrefix)
		}
		programErrs = append(programErrs, programErr)
	}
	return programErrs
}

// runtimeError describes the panic or fatal error that Go printed to the error output
// before the program exited. It returns nil if there is none.
func runtimeError(output string, input_dir string) *programError {
	headers := panicRegexp.FindAllStringSubmatchIndex(output, -1)
	if headers == nil {
		return nil
	}
	header := headers[len(headers)-1]
	raw := output[header[0]:]

	message, _, _ := strings.Cut(output[header[1]:], "\n\n")
	lines := []string{}
	for _, line := range strings.Split(message, "\n") {
		if !strings.HasPrefix(line, "[signal ") {
			lines = append(lines, line)
		}
	}

	programErr := &programError{
		Kind:    kindRuntime,
		Message: strings.TrimSpace(strings.Join(lines, "\n")),
		Type:    output[header[2]:header[3]],
		Raw:     strings.TrimSpace(raw),
	}
	programErr.locate(goroutineStack(raw, goroutineRegexp, input_dir))
	return programErr
}

// timeoutError describes where the program was when it was stopped,
// from the stacks that Go prints when a program receives SIGQUIT.
func timeoutError(output string, input_dir string) *programError {
	programErr := &programError{Kind: kindTimeout}
	programErr.locate(goroutineStack(output, mainGoroutineRegexp, input_dir))
	return programErr
}

func (e *programError) locate(stack []stackFrame) {
	if len(stack) == 0 {
		return
	}
	e.Stack = stack
	e.File = stack[0].File
	e.StartLine = stack[0].Line
}

// goroutineStack returns the frames of the first goroutine that matches header
// which are in the student's file, innermost first.
func goroutineStack(output string, header *regexp.Regexp, input_dir string) []stackFrame {
	location := header.FindStringIndex(output)
	if location == nil {
		return nil
	}
	goroutine, _, _ := strings.Cut(output[location[1]:], "\n\n")
	lines := strings.Split(goroutine, "\n")

	stack := []stackFrame{}
	for i := 0; i+1 < len(lines); i++ {
		match := frameFileRegexp.FindStringSubmatch(lines[i+1])
		if match == nil || strings.HasPrefix(lines[i], "\t") || strings.HasPrefix(lines[i], "created by ") {
			continue
		}

		file := relativePath(match[1], input_dir)
		if file != entryFile {
			continue
		}
		function := lines[i]
		if args := strings.LastIndex(function, "("); args >= 0 {
			function = function[:args]
		}
		line, _ := strconv.Atoi(match[2])
		stack = append(stack, stackFrame{Line: line, File: file, Function: strings.TrimPrefix(function, "main.")})
	}
	return stack
}

func relativePath(file string, input_dir string) string {
	dirs := []string{input_dir}
	if resolved, err := filepath.EvalSymlinks(input_dir); err == nil {
		dirs = append(dirs, resolved)
	}
	for _, dir := range dirs {
		if relative, err := filepath.Rel(dir, file); err == nil && filepath.IsLocal(relative) {
			return filepath.ToSlash(relative)
		}
	}
	return file
}
