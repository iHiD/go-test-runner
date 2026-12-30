# Exercism's Go Test Runner

![Go CI](https://github.com/exercism/go-test-runner/workflows/Run%20linter%20and%20tests/badge.svg)
[![Coverage Status](https://coveralls.io/repos/github/exercism/go-test-runner/badge.svg)](https://coveralls.io/github/exercism/go-test-runner)

This is [Exercism's test runner](https://github.com/exercism/v3-docs/tree/master/anatomy/track-tooling/test-runners#test-runners) for the Go track.

## Executing the Test Runner

The test runner requires 2 parameters:

- `input_dir`: the path containing the solution to test
- `output_dir`: the output path for the test results

### Local Development

```bash
go run . testrunner/testdata/practice/passing outdir
```

#### Run the package tests

```bash
go test ./...
```

#### Run the linter

Linting (and testing) is performed in a [github action workflow - test.yml](.github/workflows/test.ym). You can [install golangci-lint locally](https://golangci-lint.run/usage/install/#local-installation) and then run:

```bash
golangci-lint run ./...
```

#### Interactive Debug / REPL

The original AST parsing code was developed [using a Jupyter interactive Go REPL](https://jupyter.readthedocs.io/en/latest/install/notebook-classic.html) thanks to the [gophernotes project](https://github.com/gopherdata/gophernotes). Consult the gophernotes docs for installation instructions. Once installed, you should be able to view, run, and modify the provided debug code "live" without constantly recompiling:

```bash
# assuming python3 with notebook installed via pip3, ymmv
python3 -m notebook ast_debug.ipynb
```

### Docker

A docker container is used to run the test runner against submitted exercises. To build the container locally, execute the following from the repository `root` directory:

```bash
docker build -t exercism/go-test-runner .
```

Run the test runner in the container by passing in the slug name, and absolute paths to the exercise (solution) and a writeable tmp directory. These directories should be mounted as volumes:

```bash
docker run --network none --read-only -v $(pwd)/testrunner/testdata/practice/gigasecond:/solution -v /tmp:/tmp exercism/go-test-runner gigasecond /solution /tmp
```

For troubleshooting / debug you can name the container, run it in interactive mode, and detach from it using:

```bash
docker run --name exercism-go-test-runner -d -i --network none --read-only -v $(pwd)/testrunner/testdata/practice/gigasecond:/solution -v /tmp:/tmp exercism/go-test-runner gigasecond /solution /tmp
# You can then access the container as follows:
docker exec -it $(docker ps -q --filter name=exercism-go-test-runner) /bin/sh
```

### External Go packages

Some extra Go packages that are not part of the standard library are downloaded when the docker image is built.
This allows students to use these external packages in their solutions.

The list of external packages and their versions is in `external-packages/go.mod`.

To add or remove a package from the list of external packages supported:

1. Add/remove the corresponding import from `external-packages/deps.go`
2. Run `go mod tidy` inside the `external-packages` directory
3. Commit `deps.go` along with the changes to `go.mod` and `go.sum` produced by `go mod tidy`.

Note: The Go version declared in the `go.mod` file of the `external-packages` module should be the same as the version in the `go.mod` file of the exercises students download.
This is because the Go version in the `go.mod` file affects the indirect dependencies that are downloaded, and consequently the `go.sum` file that is generated.
A student can have a `go.mod` file declaring only supported dependencies, but if the Go version in that `go.mod` is different from the Go version in `external-packages/go.mod`, their `go.sum` may include more dependencies than `external-packages/go.sum`, which means they won't be able to run the solution.

## Subtests

The test runner is responsible for [returning the `test_code` field](https://github.com/exercism/v3-docs/blob/master/anatomy/track-tooling/test-runners/interface.md#command), which should be a copy of the test code corresponding to each test result.

For top-level tests, the AST is used to return the function code directly. For [tests containing subtests](https://blog.golang.org/subtests), additional processing is required. To ease the burden of advanced AST processing on unstructured / non deterministic test code, subtests should adhere to the following specification. **If a test employs subtests, do not mix it with test or other code outside of the Run() call.**

- Subtests not meeting the spec will be treated as top-level tests, with the entire test function code being returned for every subtest.
- Assertions/outputs made outside of the Run() call will not be included in the result JSON because the "parent" tests are removed from the results if subtests are present. (Parent test reports were confusing to students because they did not include any assertion or `fmt.Println` output.)

At some point, we may [implement a static analyzer](https://rauljordan.com/2020/11/01/custom-static-analysis-in-go-part-1.html) which warns the exercise submitter when they commit subtests not meeting the specification.

### Subtest Format Specification

The specification is annotated in the comments of the following example test:

```go
func TestParseCard(t *testing.T) {
  // There can be additional code here, it will be shown for all subtests.
  // If the code here includes assignments, the test data variable below needs to be called "tests".

  tests := []struct {
    name string // The name field is required
    card string
    want int
  }{
    // The relevant test data will be parsed out individually for each subtest
    {
      // spaces are fine in a test name, but do not mix them with underscores
      // - because the extraction code won't be able to find it
      name: "parse queen",
      card: "queen",
      want: 10,
    },
    // For example, this element will be parsed for `TestParseCard/parse_king`
    {
      name: "parse king",
      card: "king",
      want: 10,
    },
  }

  // There can be additional code here, it will be shown for all subtests.

  // The contents of the function literal will be extracted as the test code
  for _, tt := range tests {
    // The Run() call must be the first statement in the for loop
    t.Run(tt.name, func(t *testing.T) {
      // This code block will be pulled into the resulting test_code field
      if got := ParseCard(tt.card); got != tt.want {
        t.Errorf("ParseCard(%s) = %d, want %d", tt.card, got, tt.want)
      }
    })
  }

  // There can be additional code here, it will be shown for all subtests.
}
```

The test code above will result in the following `test_code` field, corresponding to the test named `TestParseCard/parse_queen`:

```go
tt := struct {
  name string
  card string
  want int
}{
  name: "parse queen",
  card: "queen",
  want: 10,
}
if got := ParseCard(tt.card); got != tt.want {
  t.Errorf("ParseCard(%s) = %d, want %d", tt.card, got, tt.want)
}
```

## Providing Additional Testing Flags

Exercises can supply additional flags that will be included when the test runner executes the `go test` command.
This is done via the `.meta/config.json` file of the exercise. See example below.

```json
{
  // ...
  "custom": {
    "testingFlags": ["-race"]
  }
}
```

Currently, only the flag `-race` is supported.
If more flags should be allowed in the future, they first need to be added to the `allowedTestingFlags` list in `testrunner/execute.go`.

## Assigning Task Ids

For concept exercises, the output of the test runner can contain [task ids][task-id] for the different test cases.
These ids are used on the website to associate the test result with the corresponding task in the exercise.
This leads to a great user experience for the students.

The test runner output will only contain task ids if they were explicitly enabled in the `.meta/config.json` file for the exercise as shown below (otherwise task ids are omitted):

```json
{
  // ...
  "custom": {
    "taskIdsEnabled": true
  }
}
```

Note that this flag should only ever be set for concept exercises.
Task ids are currently not supported for practice exercise.

There are two ways the test runner can assign task ids for concept exercises.

### Implicit Task Id Assignment

If `"taskIdsEnabled": true` was set but there are no explicit task ids found in the test file, the test runner will automatically assign task ids.
It assumes each parent test corresponds to one task and will assign task id 1 to the first parent test and its sub-tests, task id 2 to the next one etc.

For most concept exercises, we have this 1 to 1 relationship between tests and tasks.
This implicit assignment means we do not need to add anything to the test files to get task ids in the test runner output.
We only need to set the type in the config as shown above.

You can test this locally end-to-end via `go run . testrunner/testdata/concept/conditionals outdir`.

### Explicit Task Id Assignment

If the implicit system would lead to wrong task ids, they can be set manually via a comment in the following format that is added for the test function:

```go
// testRunnerTaskID=1
func TestSomething(t *testing.T) {
  // ...
}
```

Sub-tests automatically get the task id from their parent, they don't need any explicit assignment.

You can test this locally end-to-end via `go run . testrunner/testdata/concept/conditionals-with-task-ids outdir`.

Explicit task id assignment will only take effect if an explicit task id was found on every parent test in the test file.
Otherwise no task ids will be set at all.

Finding the task id is robust again other comments before or after or in the same line as the `testRunnerTaskID` comment, see the [conditionals-with-task-ids test file][task-id-comments-examples] for examples.

## Running a program

The runner can also run a student's program once, connected to a caller on the other end of two named pipes.
The program calls functions from a small library, each call goes to the caller over one pipe, and the reply comes back over the other.
The caller decides what each call does.

A caller that runs one program several times builds it once, so building and running are two scripts:

- `./bin/build-program.sh $PATH_TO_FILES` builds the `main` package in `$PATH_TO_FILES` with `go build`, and leaves the program in that folder as `program`.
  The folder needs a `go.mod` file.
- `./bin/run-program.sh $PATH_TO_FILES` runs that program once.
  The caller can run it as many times as it wants after one build.

The caller sets two environment variables before it starts either script:

- `INTEROP_CALLS` is the path of the pipe to which the program writes its calls.
- `INTEROP_REPLIES` is the path of the pipe from which the program reads the reply to each call.

The scripts run the `build-program` and `run-program` commands ([cmd/build-program](cmd/build-program), [cmd/run-program](cmd/run-program)), which call `programrunner.Build` and `programrunner.Run`.
The output, error output and exit code of `build-program.sh` are those of `go build`, so a program that doesn't compile gives an exit code other than 0.
The program's output, error output and exit code are the same as when it is run by hand.
If the caller sends `INT` to `run-program`, it passes the signal on to the program.
If a signal ends the program, `run-program` exits with 128 plus the signal's number.

Everything on the calls pipe is one line of fields with a tab between them.
Inside a field, a tab is written `\t`, a new line `\n`, a carriage return `\r` and a backslash `\\`.
That covers a call's arguments and the value in its reply too.

Both commands can also send events to the caller on the calls pipe.
An event is a line that starts with `@` and the event's name, followed by the event's fields.
An event gets no reply.
Events and calls share one pipe, so the caller reads them in the order they happened.

Each command starts with a `launched` event.
Its fields are the features the runner supports:

```
@launched	tests.results_per_test	tests.task_ids	programs.stdout	programs.structured_errors	programs.executed_lines	programs.stdout_per_line
```

The list is the same on every run.
The names that start with `tests.` are the features of a test run, which are the ones that version 3 of `results.json` stands for.
The names that start with `programs.` are the features of a program run.
`programs.stdout` means that what the program prints reaches the caller unchanged.
`programs.structured_errors` means that errors reach the caller as data, as the next section describes.
`programs.executed_lines` means that the program reports each line of `main.go` as it runs, as "Lines" below describes.
`programs.stdout_per_line` means that the program reports each print in `main.go` with its line, as "Prints" below describes.

### Errors (`programs.structured_errors`)

When the program doesn't compile, `build-program` sends an `error_raised` event for each error that `go build` reports.
When the program panics or is stopped for running too long, `run-program` sends one.
The event's fields are the kind, the line of the student's file, the type and the message, in that order.
After those come pairs of a name and a value.

| Field | Sent for | Value |
|---|---|---|
| kind | Every error | `syntax`, `compile`, `runtime` or `timeout` |
| line | Every error where the line is known, and empty for the rest | The line, counted from 1 |
| type | `runtime`, and empty for the rest | `panic` or `fatal error`, which are the two ways Go's runtime stops a program |
| message | Every error except `timeout`, where it is empty | The error's message alone, with no file name or position in it |
| `file` | Every error where the line is known | The student's file, relative to the folder that was run |
| `start_column` | `syntax` and `compile` | The column, counted from 1 in bytes |
| `raw` | `syntax`, `compile` and `runtime` | The text Go prints for this error, which still goes to the error output |

Go reports where an error starts and gives no end, so the event has no `end_line` or `end_column`.

After a `runtime` or `timeout` error, the command sends an `error_frame_added` event for each place in `main.go` that was running, innermost first.
Its fields are the line, the file and the function.

```
@error_raised	compile	5		undefined: jump	file	main.go	start_column	2	raw	./main.go:5:2: undefined: jump
@error_raised	compile	6		undefined: hop	file	main.go	start_column	2	raw	./main.go:6:2: undefined: hop
```

```
@error_raised	runtime	4	panic	runtime error: integer divide by zero	file	main.go	raw	panic: runtime error: integer divide by zero\n\ngoroutine 1 [running]:\n...
@error_frame_added	4	main.go	average
@error_frame_added	9	main.go	main
```

```
@error_raised	timeout	7			file	main.go
@error_frame_added	7	main.go	main
```

If `go build` fails without naming a line, for example because the folder has no `go.mod` file, the event's line is empty and the message holds the whole output.

A panic or a fatal error, such as a deadlock, is read from the text Go prints before the program exits with code 2.
Its line and its frames come from the places in `main.go` that the goroutine that panicked was running.
If the panic happened in another file, the line is the place in `main.go` that led there.

The caller stops a program by sending `TERM` to `run-program`.
`run-program` then sends `QUIT` to the program, which makes Go print the stack of every goroutine, and reads the line the main goroutine was on.
It sends an error with the kind `timeout`, keeps those stacks out of the error output and exits with code 143.
If Go can't give the main goroutine's stack, the event's line is empty.
The program runs in its own process group, so a signal sent to `run-program`'s group reaches the program only through `run-program`.
On Linux, the kernel kills the program if `run-program` dies first.

A program that calls `os.Exit`, or that the library stops after a failed call, sends no error.

[programrunner/testdata/maze](programrunner/testdata/maze) holds an example: a maze library, the Go layer that sends its calls, and a solution.
The library is a package of its own, `maze`, so the solution calls `maze.Move()`.
The library and that layer come from the caller's side, and are only here for the tests.
The fake caller in [programrunner/fake_caller_test.go](programrunner/fake_caller_test.go) stands in for the caller in the tests.
Named pipes are made with `mkfifo`, so these tests are skipped on Windows.

### Lines (`programs.executed_lines`)

The program sends these events as it runs:

| Event | Fields | When |
|---|---|---|
| `@line_started` | The line | Before each line of `main.go` runs |
| `@variable_changed` | The line that made the change, the variable's name, its value | Once for each local variable or parameter that a line changed |
| `@lines_stopped` | The line | In place of the 10,001st `@line_started` |

- The changes a line made are sent before the next `@line_started` in the same function call, or before the function returns.
- If a line calls a function and then sets a variable from the result, the change arrives after the called function's lines, and it names the calling line.
- A function's parameters are sent as changes on the function's first line.
- A loop's line is sent each time the loop goes round, with the changes made by `i++` or by the next element of a `range`.
- After `@lines_stopped` the program carries on with no more line or variable events, and its calls still reach the caller.

Each value is text, cut at 100 characters:

| Value | Text |
|---|---|
| A string | Quoted as in Go, `"a\tb"` |
| A number or a bool | As `fmt.Println` prints it, `3`, `2.5`, `true` |
| A rune or a byte | Its number, because Go stores it as one |
| A slice or an array | `[1, 2]` |
| A map | `{"a": 1, "b": 2}`, with the entries in order of their text |
| A struct | `Robot{Name: "r", X: 1}` |
| A pointer | `&` and what it points to, or `nil` |
| A value with an `Error` or a `String` method | What that method returns |
| A function or a channel | `<func>` or `<chan>` |

For example, this program:

```go
package main

import "solution/maze"

func walk(steps int) int {
	for i := 0; i < steps; i++ {
		maze.Move()
	}
	return steps
}

func turn() {
	turns := 0
	maze.TurnLeft()
	turns++
}

func main() {
	walked := walk(2)
	turn()
	walked += 1
}
```

sends these lines, after `program_started`:

```
@line_started	19
@line_started	6
@variable_changed	6	steps	2
@variable_changed	6	i	0
@line_started	7
move	7
@line_started	6
@variable_changed	6	i	1
@line_started	7
move	7
@line_started	6
@variable_changed	6	i	2
@line_started	9
@variable_changed	19	walked	2
@line_started	20
@line_started	13
@variable_changed	13	turns	0
@line_started	14
turn_left	14
@line_started	15
@variable_changed	15	turns	1
@line_started	21
@variable_changed	21	walked	3
```

Go has no hook that calls a program on every line, so `build-program` adds the calls to the code.
[linetrace](linetrace) writes a copy of `main.go` with a call to the tracer before each statement, on the same line as the statement, so every line keeps its number.
Each call names the local variables in scope, and the tracer sends the ones that changed.
`go build -overlay` builds the program from that copy and the tracer ([linetrace/tracer](linetrace/tracer)), and leaves the student's files as they are.

If that build fails, `build-program` builds the student's code as it is, which gives the output and the errors of a normal build.
If the student's code builds, it runs without sending its lines.

Naming a variable counts as using it in Go, so the copy would hide the error `declared and not used`.
Before the traced build, `build-program` type-checks the package with `go/types`, which takes a few milliseconds.
If a variable in `main.go` is declared and not used, it builds the student's code first, so the student sees the error.

These parts of a program are not traced:

- Only `main.go` is traced, and other files run untraced.
- Package-level variables are not local, so their changes show nowhere.
- A variable that a function literal shares with the function around it is reported twice when the function literal changes it: on the function literal's line, and on the line that called it.
- A change made by a function's `return` line, such as to a named result, is not sent.
- If an inner block declares a variable with the name of an outer one, the outer one is reported again when the block ends.
- Several statements on one line make one event.
  A statement that covers several lines reports its first line.
- Events from two goroutines would mix.

### Prints (`programs.stdout_per_line`)

When a print in `main.go` runs, the program sends `@stdout_written` with the print's line and its text, escaped.
The text then reaches stdout as well, and the caller cuts each sent text out of stdout, so it shows once.

The copy of `main.go` that `build-program` traces also passes each print to the tracer, keeping the line numbers:

| In `main.go` | In the traced copy |
|---|---|
| `fmt.Println(x)` on line 12 | `fmt.Fprintln(worldsTraceStdout(12), x)` |
| `fmt.Fprintf(os.Stdout, "%d", n)` on line 12 | `fmt.Fprintf(worldsTraceWriter(12, os.Stdout), "%d", n)` |

The same goes for `Print` and `Printf`, for `fmt` imported under another name or with a dot, and for `Fprint`.
`worldsTraceWriter` leaves any writer other than `os.Stdout` as it is.
A print gets the line of its statement, so a print that covers several lines reports its first line.
Prints are still sent after `@lines_stopped`.

These prints reach stdout with no line, and the caller shows them after the program's other events:

- Prints in files other than `main.go`.
- Writes that don't go through `fmt`'s print functions, such as `os.Stdout.WriteString` or a `bufio.Writer`.
- A print function used as a value, such as `p := fmt.Println`.
- Every print, if the traced build fails.

When the tracer runs a `String` method to show a variable's value, anything that method prints is dropped, because the program would not have printed it without the tracer.

## Known limitations

Besides what is mentioned in the open issues, the test runner has the following limitations currently.

- The test runner assumes all test functions `func Test...` can be found in one file.
- The `cases_test.go` file is ignored when extracting the code for the test.
- Sub-tests need to follow a certain format, see details above.

[task-id]: https://exercism.org/docs/building/tooling/test-runners/interface#h-task-id
[task-id-comments-examples]: https://github.com/exercism/go-test-runner/tree/main/testrunner/testdata/concept/conditionals-with-task-ids
