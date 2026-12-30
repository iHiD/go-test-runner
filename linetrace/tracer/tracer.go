// Package tracer is copied into the student's main package when the program is built,
// and receives the calls that linetrace.Rewrite inserts into the student's code.
// Its names start with worldsTrace so that they don't clash with the student's own.
// Each line is sent to the caller as it starts, and each change to a variable when the
// next line starts, on the pipe that carries the program's calls. So the caller reads
// lines, changes and calls in the order they happened.
package tracer

// The imports have names of their own, because an import clashes with anything of the same name in the student's package.
import (
	worldsTraceFmt "fmt"
	worldsTraceIO "io"
	worldsTraceOS "os"
	worldsTraceReflect "reflect"
	worldsTraceSort "sort"
	worldsTraceStrconv "strconv"
	worldsTraceStrings "strings"
	worldsTraceSync "sync"
	worldsTraceAtomic "sync/atomic"
	worldsTraceUTF8 "unicode/utf8"
)

const worldsTraceLineLimit = 10_000

const worldsTraceValueLimit = 100

var worldsTraceOut = worldsTraceOpen()

var worldsTraceLock worldsTraceSync.Mutex

// worldsTraceOff is true when nobody is listening, and once the line limit is reached.
var worldsTraceOff worldsTraceAtomic.Bool

// worldsTraceDown is true when nobody is listening. Prints are still sent after the line limit.
var worldsTraceDown worldsTraceAtomic.Bool

// Formatting a value can run the student's own code (a String method, say), which must not be traced.
var worldsTraceFormatting worldsTraceAtomic.Bool

var worldsTraceLines int

var worldsTraceLast *worldsTraceFrame

// A frame is one call of one of the student's functions.
type worldsTraceFrame struct {
	line   int
	seen   map[string]string
	values map[string]any
}

func worldsTraceEnter() *worldsTraceFrame {
	return &worldsTraceFrame{}
}

// Line is called before each statement, with the variables that are in scope there,
// as a name and then a value. A captured variable's name starts with ^.
// It returns true so that it can also be called inside an else if's condition.
func (f *worldsTraceFrame) Line(line int, vars ...any) bool {
	worldsTraceMark(f, line, false, vars)
	return true
}

// Loop is called each time a loop goes round. The changes it finds were made by the
// loop's own statement (i++ or the next element of a range), so they belong to the loop's line.
func (f *worldsTraceFrame) Loop(line int, vars ...any) bool {
	worldsTraceMark(f, line, true, vars)
	return true
}

// Flush is called at the end of a loop's body and of a function, to send the changes
// made by the last line before the loop goes round or the function returns.
func (f *worldsTraceFrame) Flush(vars ...any) {
	worldsTraceMark(f, 0, false, vars)
}

func worldsTraceMark(f *worldsTraceFrame, line int, loop bool, vars []any) {
	if worldsTraceOff.Load() || worldsTraceFormatting.Load() {
		return
	}
	worldsTraceLock.Lock()
	defer worldsTraceLock.Unlock()
	if worldsTraceOff.Load() {
		return
	}

	changes := f.changes(vars)
	var out worldsTraceStrings.Builder
	if line == 0 {
		worldsTraceChanged(&out, f.line, changes)
		worldsTraceWrite(out.String())
		return
	}

	// Several statements on one line, such as a for's parts, make one event.
	starts := worldsTraceLast != f || f.line != line
	if starts {
		worldsTraceLines++
		if worldsTraceLines > worldsTraceLineLimit {
			worldsTraceChanged(&out, f.line, changes)
			out.WriteString("@lines_stopped\t" + worldsTraceStrconv.Itoa(line) + "\n")
			worldsTraceWrite(out.String())
			worldsTraceOff.Store(true)
			return
		}
	}
	// A function's parameters are reported on its first line.
	ownLine := loop || f.line == 0
	if !ownLine {
		worldsTraceChanged(&out, f.line, changes)
	}
	if starts {
		out.WriteString("@line_started\t" + worldsTraceStrconv.Itoa(line) + "\n")
		worldsTraceLast = f
		f.line = line
	}
	if ownLine {
		worldsTraceChanged(&out, line, changes)
	}
	worldsTraceWrite(out.String())
}

// changes returns the name and the new text of each variable that has changed since the frame last looked.
func (f *worldsTraceFrame) changes(vars []any) [][2]string {
	if f.seen == nil {
		f.seen = map[string]string{}
		f.values = map[string]any{}
	}
	var changes [][2]string
	for i := 0; i+1 < len(vars); i += 2 {
		name, _ := vars[i].(string)
		value := vars[i+1]
		captured := worldsTraceStrings.HasPrefix(name, "^")
		name = worldsTraceStrings.TrimPrefix(name, "^")

		// A number, a string or a bool can't change in place, so an equal value needs no formatting.
		if worldsTraceBasic(value) {
			if old, ok := f.values[name]; ok && old == value {
				continue
			}
			f.values[name] = value
		} else {
			delete(f.values, name)
		}

		text := worldsTraceFormat(value)
		old, ok := f.seen[name]
		if ok && old == text {
			continue
		}
		f.seen[name] = text
		// A function literal notes the value a captured variable has when it starts,
		// and reports it only once the function literal changes it.
		if captured && !ok {
			continue
		}
		changes = append(changes, [2]string{name, text})
	}
	return changes
}

func worldsTraceChanged(out *worldsTraceStrings.Builder, line int, changes [][2]string) {
	if line == 0 {
		return
	}
	for _, change := range changes {
		out.WriteString("@variable_changed\t" + worldsTraceStrconv.Itoa(line) + "\t" + worldsTraceEscaper.Replace(change[0]) + "\t" + worldsTraceEscaper.Replace(change[1]) + "\n")
	}
}

var worldsTraceEscaper = worldsTraceStrings.NewReplacer("\\", `\\`, "\t", `\t`, "\n", `\n`, "\r", `\r`)

func worldsTraceWrite(text string) {
	if text == "" {
		return
	}
	if _, err := worldsTraceOut.WriteString(text); err != nil {
		worldsTraceOff.Store(true)
		worldsTraceDown.Store(true)
	}
}

func worldsTraceOpen() *worldsTraceOS.File {
	path := worldsTraceOS.Getenv("INTEROP_CALLS")
	if path == "" {
		worldsTraceOff.Store(true)
		worldsTraceDown.Store(true)
		return nil
	}
	file, err := worldsTraceOS.OpenFile(path, worldsTraceOS.O_WRONLY, 0)
	if err != nil {
		worldsTraceOff.Store(true)
		worldsTraceDown.Store(true)
		return nil
	}
	return file
}

// worldsTraceStdout is passed to each fmt.Fprint that the rewrite makes from a fmt.Print,
// so fmt.Println(x) on line 12 becomes fmt.Fprintln(worldsTraceStdout(12), x).
func worldsTraceStdout(line int) worldsTraceIO.Writer {
	return worldsTraceLineWriter(line)
}

// worldsTraceWriter wraps the writer of each fmt.Fprint, so that a print to os.Stdout knows its line.
func worldsTraceWriter(line int, w worldsTraceIO.Writer) worldsTraceIO.Writer {
	if file, ok := w.(*worldsTraceOS.File); ok && file == worldsTraceOS.Stdout {
		return worldsTraceLineWriter(line)
	}
	return w
}

type worldsTraceLineWriter int

// Write sends the text with its line, and then writes it to stdout as well. The caller
// cuts every sent text out of stdout, so it shows once. If the pipe is closed, the text
// still reaches stdout, without a line. fmt makes one Write for each print.
func (line worldsTraceLineWriter) Write(text []byte) (int, error) {
	// A String method that the tracer runs to show a value would not have run without the
	// tracer, so what it prints is dropped. The lock is held then, too.
	if worldsTraceFormatting.Load() {
		return len(text), nil
	}
	if !worldsTraceDown.Load() && len(text) > 0 {
		worldsTraceLock.Lock()
		if !worldsTraceDown.Load() {
			event := "@stdout_written\t" + worldsTraceStrconv.Itoa(int(line)) + "\t" + worldsTraceEscaper.Replace(string(text)) + "\n"
			if _, err := worldsTraceOut.WriteString(event); err != nil {
				worldsTraceOff.Store(true)
				worldsTraceDown.Store(true)
			}
		}
		worldsTraceLock.Unlock()
	}
	return worldsTraceOS.Stdout.Write(text)
}

func worldsTraceBasic(value any) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, string, bool:
		return true
	}
	return false
}

// worldsTraceFormat turns a value into text of at most 100 characters.
func worldsTraceFormat(value any) (text string) {
	worldsTraceFormatting.Store(true)
	defer func() {
		worldsTraceFormatting.Store(false)
		if recover() != nil {
			text = "?"
		}
	}()
	text = worldsTraceText(worldsTraceReflect.ValueOf(value), 0)
	if worldsTraceUTF8.RuneCountInString(text) > worldsTraceValueLimit {
		text = string([]rune(text)[:worldsTraceValueLimit])
	}
	return text
}

var worldsTraceStringer = worldsTraceReflect.TypeFor[worldsTraceFmt.Stringer]()
var worldsTraceError = worldsTraceReflect.TypeFor[error]()

func worldsTraceText(value worldsTraceReflect.Value, depth int) string {
	if !value.IsValid() {
		return "nil"
	}
	if depth > 4 {
		return "..."
	}
	switch value.Kind() {
	case worldsTraceReflect.Pointer, worldsTraceReflect.Interface, worldsTraceReflect.Map, worldsTraceReflect.Slice, worldsTraceReflect.Func, worldsTraceReflect.Chan:
		if value.IsNil() {
			return "nil"
		}
	}
	if value.CanInterface() {
		if value.Type().Implements(worldsTraceError) {
			return value.Interface().(error).Error()
		}
		if value.Type().Implements(worldsTraceStringer) {
			return value.Interface().(worldsTraceFmt.Stringer).String()
		}
	}

	switch value.Kind() {
	case worldsTraceReflect.String:
		return worldsTraceStrconv.Quote(value.String())
	case worldsTraceReflect.Bool:
		return worldsTraceStrconv.FormatBool(value.Bool())
	case worldsTraceReflect.Int, worldsTraceReflect.Int8, worldsTraceReflect.Int16, worldsTraceReflect.Int32, worldsTraceReflect.Int64:
		return worldsTraceStrconv.FormatInt(value.Int(), 10)
	case worldsTraceReflect.Uint, worldsTraceReflect.Uint8, worldsTraceReflect.Uint16, worldsTraceReflect.Uint32, worldsTraceReflect.Uint64, worldsTraceReflect.Uintptr:
		return worldsTraceStrconv.FormatUint(value.Uint(), 10)
	case worldsTraceReflect.Float32:
		return worldsTraceStrconv.FormatFloat(value.Float(), 'g', -1, 32)
	case worldsTraceReflect.Float64:
		return worldsTraceStrconv.FormatFloat(value.Float(), 'g', -1, 64)
	case worldsTraceReflect.Complex64, worldsTraceReflect.Complex128:
		return worldsTraceFmt.Sprint(value.Complex())
	case worldsTraceReflect.Slice, worldsTraceReflect.Array:
		parts, length := []string{}, 0
		for i := 0; i < value.Len() && length <= worldsTraceValueLimit; i++ {
			parts = append(parts, worldsTraceText(value.Index(i), depth+1))
			length += len(parts[i]) + 2
		}
		return "[" + worldsTraceStrings.Join(parts, ", ") + "]"
	case worldsTraceReflect.Map:
		parts := make([]string, 0, value.Len())
		for _, key := range value.MapKeys() {
			parts = append(parts, worldsTraceText(key, depth+1)+": "+worldsTraceText(value.MapIndex(key), depth+1))
		}
		worldsTraceSort.Strings(parts)
		return "{" + worldsTraceStrings.Join(parts, ", ") + "}"
	case worldsTraceReflect.Struct:
		parts, length := []string{}, 0
		for i := 0; i < value.NumField() && length <= worldsTraceValueLimit; i++ {
			parts = append(parts, value.Type().Field(i).Name+": "+worldsTraceText(value.Field(i), depth+1))
			length += len(parts[i]) + 2
		}
		return value.Type().Name() + "{" + worldsTraceStrings.Join(parts, ", ") + "}"
	case worldsTraceReflect.Pointer:
		return "&" + worldsTraceText(value.Elem(), depth+1)
	case worldsTraceReflect.Interface:
		return worldsTraceText(value.Elem(), depth)
	case worldsTraceReflect.Func:
		return "<func>"
	case worldsTraceReflect.Chan:
		return "<chan>"
	}
	return "<" + value.Kind().String() + ">"
}
