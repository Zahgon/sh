package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"mvdan.cc/sh/v3/interp"
)

var command = flag.String("c", "", "command to be executed")

func main() {
	flag.Parse()
	err := runAll()
	if es, ok := errors.AsType[interp.ExitStatus](err); ok {
		os.Exit(int(es))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runAll() error { _ = "STUB: not implemented"; return nil }

func run(r *interp.Runner, reader io.Reader, name string) error {
	_ = "STUB: not implemented"
	return nil
}

func runPath(r *interp.Runner, path string) error { _ = "STUB: not implemented"; return nil }

func runInteractive(r *interp.Runner, stdin io.Reader, stdout, stderr io.Writer) error {
	_ = "STUB: not implemented"
	return nil
}
