package main

import (
	"os"

	"github.com/alex-ht/pinchbench-hermes/internal/cli"
	"github.com/alex-ht/pinchbench-hermes/internal/isolate"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "__exec" {
		isolate.ExecChild(os.Args[2:])
		return
	}
	os.Exit(cli.Main(os.Args[1:], os.Stdout, os.Stderr))
}
