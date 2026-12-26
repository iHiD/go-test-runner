package main

import (
	"log"
	"os"

	"github.com/exercism/go-test-runner/programrunner"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: run-program input_dir")
	}

	os.Exit(programrunner.Run(os.Args[1]))
}
