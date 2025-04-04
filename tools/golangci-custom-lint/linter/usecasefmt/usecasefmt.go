// Package usecasefmt is a linter that verifies if the usecase has
// the correct format, structure and naming conventions.
package usecasefmt

import (
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Name is the name of the linter.
const Name = "usecasefmt"

type PathSettings struct {
	Path string `yaml:"path"`
}

func (ps *PathSettings) Validate() error {
	if ps.Path == "" {
		return fmt.Errorf("path is required")
	}
	return nil
}

// Settings is the settings of the linter.
type Settings struct {
	Rules []*PathSettings `yaml:"rules"`

	cmdPath PathSettings `yaml:"-"`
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
			Doc:  "checks for correct use case structure and naming conventions",
			Run:  p.run,
			Flags: func() flag.FlagSet {
				fs := flag.NewFlagSet(Name, flag.ExitOnError)
				fs.StringVar(&p.settings.cmdPath.Path, "path", "", "path to the package to analyze (can be a glob pattern, e.g. ./...)")
				return *fs
			}(),
			Requires: []*analysis.Analyzer{inspect.Analyzer},
		},
	}, nil
}

// TODO:
func (p *Linter) run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Path() != "github.com/Archipelago-Team/archipelagoapp/1_usecase" {
		return nil, nil
	}

	nodeFilter := []ast.Node{
		(*ast.GenDecl)(nil),  // For struct declarations
		(*ast.FuncDecl)(nil), // For function declarations
		(*ast.CallExpr)(nil), // Function calls
	}

	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	inspect.Preorder(nodeFilter, func(n ast.Node) {
		switch node := n.(type) {
		case *ast.GenDecl:
			checkUseCaseStruct(pass, node)
		case *ast.FuncDecl:
			checkConstructor(pass, node)
			checkFuncArguments(pass, node)
		case *ast.CallExpr:
			checkCallArguments(pass, node)
		}
	})

	return nil, nil
}

func checkUseCaseStruct(pass *analysis.Pass, genDecl *ast.GenDecl) {
	if genDecl.Tok != token.TYPE {
		return
	}

	for _, spec := range genDecl.Specs {
		typeSpec, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}

		structName := typeSpec.Name.Name
		if structName == "UseCase" || !strings.HasSuffix(structName, "UseCase") {
			continue
		}

		structType, ok := typeSpec.Type.(*ast.StructType)
		if !ok {
			continue
		}

		namePrefix := strings.TrimSuffix(structName, "UseCase")

		for pos, field := range structType.Fields.List {
			if len(field.Names) != 1 {
				continue
			}

			fieldName := field.Names[0].Name
			fieldType := pass.TypesInfo.TypeOf(field.Type).String()
			parts := strings.Split(fieldType, ".")
			fieldType = parts[len(parts)-1]

			if strings.HasSuffix(fieldType, "Repositories") {
				if pos != 0 {
					report(pass, field.Pos(), "%sRepositories must be the first field in the struct", namePrefix)
				}

				if fieldName != "repo" || fieldType != namePrefix+"Repositories" {
					report(pass, field.Pos(), "Invalid repository field: expected format %sRepositories", namePrefix)
				}
			} else if strings.HasSuffix(fieldType, "Services") {
				if pos > 1 {
					report(pass, field.Pos(), "%sServices must be the after the repositories field in the struct and before any use case dependencies", namePrefix)
				}

				if fieldName != "srv" || fieldType != namePrefix+"Services" {
					report(pass, field.Pos(), "Invalid service field %q: expected format srv \"srv %sServices\"",
						fieldName+" "+fieldType,
						namePrefix,
					)
				}
			} else if strings.HasSuffix(fieldType, "UseCase") {
				trimmedFieldType := strings.TrimSuffix(fieldType, "UseCase")
				expectedFieldName := string(unicode.ToLower(rune(trimmedFieldType[0]))) + trimmedFieldType[1:]
				if fieldName != expectedFieldName {
					report(pass, field.Pos(), "Invalid use case dependency %s: expected field name %s", fieldName, expectedFieldName)
				}
			} else {
				report(pass, field.Pos(), "Invalid field %q: only repositories, services, or other use cases are allowed", fieldName+" "+fieldType)
			}
		}
	}
}

func checkConstructor(pass *analysis.Pass, funcDecl *ast.FuncDecl) {
	if !strings.HasPrefix(funcDecl.Name.Name, "New") {
		return
	}

	constructorName := funcDecl.Name.Name
	structName := strings.TrimPrefix(constructorName, "New")

	// Extract the struct name pattern (e.g., UseCase, Services, Repositories)
	var structTypeSuffix string
	for _, suffix := range []string{"UseCase", "Services", "Repositories"} {
		if strings.HasSuffix(structName, suffix) {
			structTypeSuffix = suffix
			break
		}
	}

	if structTypeSuffix == "" {
		return // Not a recognized struct type
	}

	baseName := strings.TrimSuffix(structName, structTypeSuffix)

	if funcDecl.Type.Results == nil || len(funcDecl.Type.Results.List) != 1 {
		report(pass, funcDecl.Pos(), "Invalid constructor: expected to return %s%s", baseName, structTypeSuffix)
		return
	}

	returnType := pass.TypesInfo.TypeOf(funcDecl.Type.Results.List[0].Type).String()
	if !strings.HasSuffix(returnType, structName) {
		report(pass, funcDecl.Pos(), "Invalid return type: expected %s%s", baseName, structTypeSuffix)
		return
	}

	// Collect the parameter types from the constructor
	paramTypes := map[string]string{}
	for _, param := range funcDecl.Type.Params.List {
		paramType := pass.TypesInfo.TypeOf(param.Type).String()
		for _, paramName := range param.Names {
			paramTypes[paramName.Name] = paramType
		}
	}

	// Find the struct corresponding to the constructor
	var useCaseStruct *ast.StructType
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}
			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if typeSpec.Name.Name == structName {
					useCaseStruct, ok = typeSpec.Type.(*ast.StructType)
					if !ok {
						continue
					}
					break
				}
			}
		}
	}

	if useCaseStruct == nil {
		report(pass, funcDecl.Pos(), "Struct %s%s not found for constructor", baseName, structTypeSuffix)
		return
	}

	for _, field := range useCaseStruct.Fields.List {
		if len(field.Names) != 1 {
			continue
		}
		fieldName := field.Names[0].Name
		fieldType := pass.TypesInfo.TypeOf(field.Type).String()

		paramType, found := paramTypes[fieldName]
		if !found {
			report(pass, field.Pos(), "Field %s is not passed as a parameter in the constructor %s", fieldName, constructorName)
			continue
		}

		if paramType != fieldType {
			report(pass, field.Pos(), "Field %s type mismatch: expected %s, got %s", fieldName, fieldType, paramType)
		}
	}
}

func checkFuncArguments(pass *analysis.Pass, funcDecl *ast.FuncDecl) {
	// Get the parameter list
	params := funcDecl.Type.Params.List
	if len(params) < 3 {
		return
	}

	// Check if the function parameters are multiline
	if !isMultiLine(pass.Fset, params) {
		// Report a diagnostic if parameters aren't multiline
		report(pass, funcDecl.Pos(), "function '%s' should have its parameters in a multiline format", funcDecl.Name.Name)
	}
}

// isMultiLine checks if the parameters are on separate lines
func isMultiLine(fset *token.FileSet, params []*ast.Field) bool {
	for i := 1; i < len(params); i++ {
		prevLine := fset.Position(params[i-1].Pos()).Line
		currLine := fset.Position(params[i].Pos()).Line

		// If any consecutive parameters are on the same line, return false
		if prevLine == currLine {
			return false
		}
	}
	return true
}

// checkCallArguments checks if a function call's arguments are multiline
func checkCallArguments(pass *analysis.Pass, callExpr *ast.CallExpr) {
	if len(callExpr.Args) < 3 {
		return
	}

	selExpr, ok := callExpr.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}

	if getFirstIdentFromExpr(selExpr.X) != "uc" {
		return
	}

	if !isMultiLineExpr(pass.Fset, callExpr.Args) {
		report(pass, callExpr.Pos(), "function call with 3+ arguments should split them into multiple lines")
	}
}

// getFirstIdentFromExpr traverses expressions to find the first *ast.Ident node.
func getFirstIdentFromExpr(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return getFirstIdentFromExpr(e.X)
	default:
		return ""
	}
}

// isMultiLineExpr checks if the arguments are on separate lines for function calls
func isMultiLineExpr(fset *token.FileSet, args []ast.Expr) bool {
	for i := 1; i < len(args); i++ {
		prevLine := fset.Position(args[i-1].Pos()).Line
		currLine := fset.Position(args[i].Pos()).Line

		if prevLine == currLine {
			return false
		}
	}
	return true
}

func report(pass *analysis.Pass, pos token.Pos, format string, args ...any) {
	pass.Reportf(pos, format, args...)
}
