package main

import (
	"fmt"
	"os"

	"github.com/krhubert/goclean/tools/gowrench/internal/mod"
	"github.com/krhubert/goclean/tools/internal/cmdflag"
)

func main() {
	cmdflag.HandleChdirFlag("")

	if len(os.Args) == 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s [mod]\n", os.Args[0])
		os.Exit(1)
	}

	switch os.Args[1] {
	case "mod":
		mod.Main(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
