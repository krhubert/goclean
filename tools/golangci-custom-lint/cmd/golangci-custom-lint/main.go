package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/krhubert/goclean/tools/golangci-custom-lint/config"
	"github.com/krhubert/goclean/tools/golangci-custom-lint/linter"

	"golang.org/x/tools/go/analysis/multichecker"
)

type flagSet struct {
	flag.FlagSet

	config   string
	noConfig bool
}

func newMainFlagSet(name string, errorHandling flag.ErrorHandling) *flagSet {
	fs := &flagSet{}
	fs.Init(name, errorHandling)
	fs.Usage = func() {}
	fs.SetOutput(io.Discard)
	return fs
}

func (f *flagSet) StringVar(p *string, name, value, usage string) {
	f.FlagSet.StringVar(p, name, value, usage)
	flag.StringVar(p, name, value, usage)
}

func (f *flagSet) BoolVar(p *bool, name string, value bool, usage string) {
	f.FlagSet.BoolVar(p, name, value, usage)
	flag.BoolVar(p, name, value, usage)
}

func main() {
	flagSet := newMainFlagSet("golangci-custom-lint", flag.ContinueOnError)
	flagSet.BoolVar(&flagSet.noConfig, "no-config", false, "Disable loading config file")
	flagSet.StringVar(&flagSet.config, "config", "", "Path to the config file")

	if err := flagSet.Parse(os.Args[1:]); err != nil && strings.Contains(err.Error(), "config") {
		exitf("Error parsing flags: %v\n", err)
	}

	if flagSet.noConfig && flagSet.config != "" {
		exitf("Error: -no-config cannot be used with -config\n")
	}

	var cfg config.Config
	if flagSet.noConfig {
		cfg = config.New()
	} else {
		var err error
		cfg, err = config.Load(flagSet.config)
		if err != nil {
			exitf("Error loading config: %v\n", err)
		}
	}

	linter, err := linter.New(cfg)
	if err != nil {
		exitf("Error creating linter: %v\n", err)
	}

	multichecker.Main(linter.Analyzers...)
}

func exitf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format, a...)
	os.Exit(1)
}
