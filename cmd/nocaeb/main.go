package main

import (
	"fmt"
	"os"
)

const version = "0.0.0"

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: nocaeb <run|verify|replay|serve>")
		return
	}

	var err error
	switch os.Args[1] {
	case "run":
		err = runCommand(os.Args[2:])
	case "verify":
		err = verifyCommand(os.Args[2:])
	case "replay":
		err = replayCommand(os.Args[2:])
	case "serve":
		err = serveCommand(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}

	if err := commandError(os.Args[1], err); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
