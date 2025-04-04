// Package norecvptr implements a linter that forbids receiver pointers usage
// in structs with specific names or matching specific patterns.
package norecvptr

import (
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"regexp"
	"sync"

	"github.com/krhubert/goclean/tools/golangci-custom-lint/pkg/gomod"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Name is the name of the linter.
const Name = "norecvptr"

type NoRecvPtrRule struct {
	Path     string `yaml:"path"`
	Pkg      string `yaml:"pkg"`
	Struct   string `yaml:"struct"`
	Receiver string `yaml:"receiver"`

	structRe *regexp.Regexp
}

func (r NoRecvPtrRule) isSet() bool {
	return r.Path != "" || r.Pkg != "" || r.Struct != "" || r.Receiver != ""
}

func (rule *NoRecvPtrRule) Validate() error {
	if rule.Path != "" {
		if _, err := filepath.Match(rule.Path, ""); err != nil {
			return fmt.Errorf("invalid path pattern %q: %w", rule.Path, err)
		}
	}

	if rule.Pkg == "" {
		return fmt.Errorf("package name is required")
	}

	if rule.Struct == "" {
		return fmt.Errorf("struct name is required")
	}

	re, err := regexp.Compile(rule.Struct)
	if err != nil {
		return fmt.Errorf("invalid struct regexp %q: %w", rule.Struct, err)
	}
	rule.structRe = re

	if rule.Receiver != "" && !token.IsIdentifier(rule.Receiver) {
		return fmt.Errorf("invalid receiver name %q in rule: %+v", rule.Receiver, rule)
	}

	return nil
}

// Settings is the settings of the linter.
type Settings struct {
	Rules []*NoRecvPtrRule `yaml:"rules"`

	cmdRule NoRecvPtrRule `yaml:"-"`
}

type Linter struct {
	settings Settings
	reported sync.Map
}

func NewLinter(s Settings) (*Linter, error) {
	for _, rule := range s.Rules {
		if err := rule.Validate(); err != nil {
			return nil, fmt.Errorf("norecvptr: invalid rule: %w", err)
		}
	}

	return &Linter{
		settings: s,
	}, nil
}

func (p *Linter) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{
		{
			Name: Name,
			Doc:  "checks for receiver pointers usage",
			Run:  p.run,
			Flags: func() flag.FlagSet {
				fs := flag.NewFlagSet(Name, flag.ExitOnError)
				fs.StringVar(&p.settings.cmdRule.Path, "path", "", "path to the package to analyze (can be a glob pattern, e.g. ./...)")
				fs.StringVar(&p.settings.cmdRule.Pkg, "pkg", "", "name of the package to check")
				fs.StringVar(&p.settings.cmdRule.Struct, "struct", "", "name or regexp of the struct to check for pointer receivers")
				fs.StringVar(&p.settings.cmdRule.Receiver, "receiver", "", "expected name of the receiver (if empty, any receiver is allowed)")
				return *fs
			}(),
			Requires: []*analysis.Analyzer{inspect.Analyzer},
		},
	}, nil
}

func (p *Linter) run(pass *analysis.Pass) (any, error) {
	if p.settings.cmdRule.isSet() {
		if err := p.settings.cmdRule.Validate(); err != nil {
			return nil, fmt.Errorf("norecvptr: invalid command line rule: %w", err)
		}
		p.settings.Rules = append(p.settings.Rules, &p.settings.cmdRule)
	}

	for _, file := range pass.Files {
		filename := pass.Fset.File(file.Pos()).Name()
		modFile, err := gomod.GoModFile(filename)
		if err != nil {
			return nil, fmt.Errorf("failed to get go.mod file: %w", err)
		}

		filename, err = filepath.Rel(filepath.Dir(modFile), filename)
		if err != nil {
			// this is probably a temporary file or a file outside the module
			// skip it
			continue
		}

		for _, rule := range p.settings.Rules {
			p.checkRule(pass, file, filename, rule)
		}

	}
	return nil, nil
}

func (p *Linter) checkRule(
	pass *analysis.Pass,
	file *ast.File,
	filename string,
	rule *NoRecvPtrRule,
) {
	// Linter that checks for receiver pointers usage in structs
	// process only files that match the path
	if file.Name.Name != rule.Pkg {
		return
	}

	if rule.Path != "" {
		if matched, _ := filepath.Match(rule.Path, filename); !matched {
			return
		}
	}

	inspector, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return
	}

	nodeFilter := []ast.Node{
		(*ast.FuncDecl)(nil),
	}

	inspector.Nodes(nodeFilter, func(n ast.Node, push bool) bool {
		// receiver is only defined for methods
		// and method must have exactly one receiver
		// if there are more then let's skip to to avoid false positives
		node := n.(*ast.FuncDecl)
		if node.Recv == nil || len(node.Recv.List) != 1 {
			return true
		}

		// skip already reported nodes
		if _, loaded := p.reported.LoadOrStore(node.Pos(), true); loaded {
			return true
		}

		var structName string
		filed := node.Recv.List[0]

		if _, ok := filed.Type.(*ast.StarExpr); ok {
			structName = filed.Type.(*ast.StarExpr).X.(*ast.Ident).Name
		} else if indent, ok := filed.Type.(*ast.Ident); ok {
			structName = indent.Name
		} else {
			// can't determine struct name
			return true
		}

		// skip if the struct name does not match the expected one
		if !rule.structRe.MatchString(structName) {
			return true
		}

		if _, ok := filed.Type.(*ast.StarExpr); ok {
			pass.Report(analysis.Diagnostic{
				Pos:      node.Pos(),
				Category: Name,
				Message:  fmt.Sprintf("func(%s %s) %s - receiver should not be a pointer", filed.Names[0].Name, structName, node.Name.Name),
				SuggestedFixes: []analysis.SuggestedFix{
					{
						Message: fmt.Sprintf("remove pointer from receiver %s", structName),
						TextEdits: []analysis.TextEdit{
							{
								Pos:     filed.Type.Pos(),
								End:     filed.Type.Pos() + 1,
								NewText: []byte(""),
							},
						},
					},
				},
			})
		}

		if len(filed.Names) == 0 {
			pass.Report(analysis.Diagnostic{
				Pos:      node.Pos(),
				Category: Name,
				Message:  fmt.Sprintf("func(%s) %s - missing receiver name", structName, node.Name.Name),
				SuggestedFixes: []analysis.SuggestedFix{
					{
						Message: "add receiver name",
						TextEdits: []analysis.TextEdit{
							{
								Pos:     filed.Pos(),
								End:     filed.Pos(),
								NewText: []byte(rule.Receiver + " "),
							},
						},
					},
				},
			})
		}

		// check receiver name
		if rule.Receiver != "" && len(filed.Names) > 0 && filed.Names[0].Name != rule.Receiver {
			pass.Report(analysis.Diagnostic{
				Pos:      node.Pos(),
				Category: Name,
				Message:  fmt.Sprintf("func(%s %s) %s - receiver name should be %s", filed.Names[0].Name, structName, node.Name.Name, rule.Receiver),
				SuggestedFixes: []analysis.SuggestedFix{
					{
						Message: fmt.Sprintf("rename receiver to %s", rule.Receiver),
						TextEdits: []analysis.TextEdit{
							{
								Pos:     filed.Names[0].Pos(),
								End:     filed.Names[0].End(),
								NewText: []byte(rule.Receiver),
							},
						},
					},
				},
			})
		}

		return true
	})
}
