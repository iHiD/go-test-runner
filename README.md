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

Both commands can also send events to the caller on the calls pipe.
An event is one line: `@`, the event's type, a tab, a line number of the student's file (0 when there is none), and optionally a tab and a JSON object.
An event gets no reply.
Events and calls share one pipe, so the caller reads them in the order they happened.

Each command starts with one event, which lists the features the runner supports:

```
@launched	0	{"features":{"tests":["results_per_test","task_ids"],"programs":["stdout","structured_errors"]}}
```

The list is the same on every run.
`tests` holds the features of a test run, which are the ones that version 3 of `results.json` stands for.
`programs` holds the features of a program run.
`stdout` means that what the program prints reaches the caller unchanged.
`structured_errors` means that errors reach the caller as data, as the next section describes.

### Errors (`programs.structured_errors`)

When the program doesn't compile, `build-program` sends an `error` event with the line of the student's file.
When the program panics or is stopped for running too long, `run-program` sends one.
The event's JSON has these keys:

| Key | Sent for | Value |
|---|---|---|
| `kind` | Every error | `syntax`, `compile`, `runtime` or `timeout` |
| `message` | Every error | The error's message alone, with no file name or position in it |
| `start_line` | Every error where the line is known | The line, counted from 1 |
| `file` | Every error where the line is known | The student's file, relative to the folder that was run |
| `type` | `runtime` | `panic` or `fatal error`, which are the two ways Go's runtime stops a program |
| `start_column` | `syntax` and `compile` | The column, counted from 1 in bytes |
| `stack` | `runtime` and `timeout`, where the line is known | The places in `main.go` that were running, innermost first, each with `line`, `file` and `function` |
| `raw` | `syntax`, `compile` and `runtime` | The text Go prints, which still goes to the error output |

Go reports where an error starts and gives no end, so the event has no `end_line` or `end_column`.

```
@error	5	{"kind":"compile","message":"undefined: jump","file":"main.go","start_line":5,"start_column":2,"raw":"# solution\n./main.go:5:2: undefined: jump"}
@error	4	{"kind":"runtime","message":"runtime error: integer divide by zero","type":"panic","file":"main.go","start_line":4,"stack":[{"line":4,"file":"main.go","function":"average"},{"line":9,"file":"main.go","function":"main"}],"raw":"..."}
@error	7	{"kind":"timeout","message":"The program ran for too long and was stopped.","file":"main.go","start_line":7,"stack":[{"line":7,"file":"main.go","function":"main"}]}
```

If the program doesn't compile, the event describes the first error from `go build`, and `raw` holds all of them.
If `go build` fails without naming a line, for example because the folder has no `go.mod` file, the event's line is 0 and `message` holds the whole output.

A panic or a fatal error, such as a deadlock, is read from the text Go prints before the program exits with code 2.
Its line and `stack` come from the frames in `main.go` of the goroutine that panicked.
If the panic happened in another file, the line is the place in `main.go` that led there.

The caller stops a program by sending `TERM` to `run-program`.
`run-program` then sends `QUIT` to the program, which makes Go print the stack of every goroutine, and reads the line the main goroutine was on.
It sends an error with the kind `timeout`, keeps those stacks out of the error output and exits with code 143.
If Go can't give the main goroutine's stack, the event's line is 0.
The program runs in its own process group, so a signal sent to `run-program`'s group reaches the program only through `run-program`.
On Linux, the kernel kills the program if `run-program` dies first.

A program that calls `os.Exit`, or that the library stops after a failed call, sends no error.

[programrunner/testdata/maze](programrunner/testdata/maze) holds an example: a maze library, the Go layer that sends its calls, and a solution.
The library and that layer come from the caller's side, and are only here for the tests.
The fake caller in [programrunner/fake_caller_test.go](programrunner/fake_caller_test.go) stands in for the caller in the tests.
Named pipes are made with `mkfifo`, so these tests are skipped on Windows.

## Known limitations

Besides what is mentioned in the open issues, the test runner has the following limitations currently.

- The test runner assumes all test functions `func Test...` can be found in one file.
- The `cases_test.go` file is ignored when extracting the code for the test.
- Sub-tests need to follow a certain format, see details above.

[task-id]: https://exercism.org/docs/building/tooling/test-runners/interface#h-task-id
[task-id-comments-examples]: https://github.com/exercism/go-test-runner/tree/main/testrunner/testdata/concept/conditionals-with-task-ids
