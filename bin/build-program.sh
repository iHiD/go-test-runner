#!/bin/sh

# Arguments:
# $1: `input_dir` - the path containing the program to build

# The caller sets INTEROP_CALLS and INTEROP_REPLIES to the paths of its two pipes.
# The build leaves the program in `input_dir`, and run-program.sh runs it from there.

# Example:
# INTEROP_CALLS=pipes/calls INTEROP_REPLIES=pipes/replies ./build-program.sh path/to/program

exec /opt/test-runner/bin/build-program "$1"
