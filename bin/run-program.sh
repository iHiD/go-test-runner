#!/bin/sh

# Arguments:
# $1: `input_dir` - the path containing the program to run

# The caller sets INTEROP_CALLS and INTEROP_REPLIES to the paths of its two pipes.

# Example:
# INTEROP_CALLS=pipes/calls INTEROP_REPLIES=pipes/replies ./run-program.sh path/to/program

exec /opt/test-runner/bin/run-program "$1"
