package main

import (
	"log"
	"os"

	"github.com/exercism/go-test-runner/programrunner"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: build-program input_dir")
	}

	os.Exit(programrunner.Build(os.Args[1]))
}
