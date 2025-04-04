package cmdflag

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/krhubert/goclean/pkg/ext/slicesx"
)

// HandleChdirFlag handles the -C flag before doing anything else.
// The -C flag must be the first flag on the command line, to make it easy to find
// even with commands that have custom flag parsing.
//
// If there's a help flag, -C does not change the directory, but
// only removes the -C flag from the command line.
//
// If help flag is empty, then default [flag.Parse] help flag is used,
// which is "-h" or "--help".
//
// Multipe help flags can be specified by passing them
// as a comma-separated string e.g. "help,h,-h,--help".
//
// HandleChdirFlag handles the flag by chdir'ing to the directory
// and then removing that flag from the command line entirely.
func HandleChdirFlag(helpFlag string) {
	if len(os.Args) == 1 {
		return
	}

	if len(os.Args) == 2 && os.Args[1] == "-C" {
		fmt.Fprintln(os.Stderr, "error: -C flag requires directory")
		os.Exit(1)
	}

	if len(os.Args) > 2 && os.Args[1] == "-C" && strings.HasPrefix(os.Args[2], "-") {
		fmt.Fprintln(os.Stderr, "error: -C directory cannot start with a dash (-)")
		os.Exit(1)
	}

	if len(os.Args) >= 2 && !strings.HasPrefix(os.Args[1], "-C=") {
		// not a -C flag, so we don't handle it
		return
	}

	if helpFlag == "" {
		helpFlag = "-h,--help"
	}

	helpFlags := strings.Split(helpFlag, ",")

	// here we are sure to have 2+ arguments, so flag can be in two forms:
	// -C <dir> or -C=<dir>
	var dir string
	switch {
	case strings.HasPrefix(os.Args[1], "-C="):
		_, dir, _ = strings.Cut(os.Args[1], "=")
		os.Args = slices.Delete(os.Args, 1, 2)

	case os.Args[1] == "-C":
		dir = os.Args[2]
		os.Args = slices.Delete(os.Args, 1, 3)
	}

	if slicesx.ContainsAny(os.Args, helpFlags...) {
		// don't chdir if help flag is present
		return
	}

	if dir == "" {
		// nothing to do if dir is empty
		return
	}

	if err := os.Chdir(dir); err != nil {
		fmt.Fprintf(os.Stderr, "error changing directory to %q: %s\n", dir, err)
		os.Exit(1)
	}
}
