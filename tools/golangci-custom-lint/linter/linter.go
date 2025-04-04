package linter

import (
	"fmt"

	"github.com/krhubert/goclean/tools/golangci-custom-lint/config"
	"github.com/krhubert/goclean/tools/golangci-custom-lint/linter/norecvptr"

	"golang.org/x/tools/go/analysis"
)

type Linter struct {
	Analyzers []*analysis.Analyzer
}

func New(cfg config.Config) (*Linter, error) {
	l := &Linter{}
	for _, name := range cfg.Linters.Enable {
		switch name {
		case norecvptr.Name:
			linter, err := norecvptr.NewLinter(cfg.Linters.Settings.NoRecvPtr)
			if err != nil {
				return nil, fmt.Errorf("linter: norecvptr load: %w", err)
			}

			analyzers, err := linter.BuildAnalyzers()
			if err != nil {
				return nil, fmt.Errorf("linter: norecvptr analyzers: %w", err)
			}
			l.Analyzers = append(l.Analyzers, analyzers...)
		}
	}
	return l, nil
}
