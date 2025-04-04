package mod

import (
	"flag"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/krhubert/goclean/pkg/ext/filepathx"

	"golang.org/x/mod/modfile"
)

var (
	verbose bool // -v flag
	sync    bool // -sync flag
	vet     bool // -submodule flag
)

func Main(args []string) {
	var flagSet flag.FlagSet

	// find go.work file
	workFilename, err := filepathx.FindUpFile(".", "go.work")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error finding go.work file: %s\n", err)
		os.Exit(1)
	}

	if err := do(workFilename, &flagSet, args); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

// do is the workhorse, broken out of main to make testing easier.
func do(
	workFilename string,
	flagSet *flag.FlagSet,
	args []string,
) error {
	flagSet.BoolVar(&verbose, "v", true, "verbose output")
	flagSet.BoolVar(&sync, "sync", false, "synchronize go version in all go.mod files with go.work")
	flagSet.BoolVar(&vet, "vet", false, "run all check, eg: go.mod submodules uses v0.0.0 version")
	if err := flagSet.Parse(args); err != nil {
		return err
	}

	if !sync && !vet {
		return fmt.Errorf("no action specified, use -sync or -submodule")
	}

	modFilename := strings.TrimSuffix(workFilename, "go.work") + "go.mod"

	modFileData, err := os.ReadFile(modFilename)
	if err != nil {
		return fmt.Errorf("error reading file %q: %w", workFilename, err)
	}

	topModFile, err := modfile.Parse(modFilename, modFileData, nil)
	if err != nil {
		return fmt.Errorf("error parsing file %q: %w", modFilename, err)
	}

	workFileData, err := os.ReadFile(workFilename)
	if err != nil {
		return fmt.Errorf("error reading file %q: %w", workFilename, err)
	}

	workFile, err := modfile.ParseWork(workFilename, workFileData, nil)
	if err != nil {
		return fmt.Errorf("error parsing file %q: %w", workFilename, err)
	}

	workDir := filepath.Dir(workFilename)

	for _, workUse := range workFile.Use {
		modFilename := path.Join(workDir, workUse.Path, "go.mod")
		modFile, err := parseModFile(modFilename)
		if err != nil {
			return err
		}

		if sync {
			if err := updateGoModFile(
				modFilename,
				modFile,
				workFile.Go.Version,
			); err != nil {
				return err
			}
		}

		if vet {
			if err := checkSubmoduleVersion(
				topModFile.Module.Mod.Path,
				modFilename,
				modFile,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

func parseModFile(modFilename string) (*modfile.File, error) {
	modFileData, err := os.ReadFile(modFilename)
	if err != nil {
		return nil, fmt.Errorf("error reading file %q: %w", modFilename, err)
	}

	modFile, err := modfile.Parse(modFilename, modFileData, nil)
	if err != nil {
		return nil, fmt.Errorf("error parsing file %q: %w", modFilename, err)
	}

	return modFile, nil
}

func updateGoModFile(
	modFilename string,
	modFile *modfile.File,
	workGoVersion string,
) error {
	modified := false
	currentGoVersion := modFile.Go.Version

	if workGoVersion != currentGoVersion {
		modified = true
		if err := modFile.AddGoStmt(workGoVersion); err != nil {
			return fmt.Errorf("error adding file %q go statement: %w", modFilename, err)
		}
	}

	if modified {
		updatedFileData, err := modFile.Format()
		if err != nil {
			return fmt.Errorf("error formatting file %q after update: %w", modFilename, err)
		}

		if err := os.WriteFile(modFilename, updatedFileData, 0o600); err != nil {
			return fmt.Errorf("error writing file %q: %w", modFilename, err)
		}
	}

	if verbose {
		if modified {
			fmt.Printf("%s: update go %s to %s\n", modFilename, currentGoVersion, workGoVersion)
		} else {
			fmt.Printf("%s: nothing to update\n", modFilename)
		}
	}

	return nil
}

func checkSubmoduleVersion(
	topModulePath string,
	modFilename string,
	modFile *modfile.File,
) error {
	submodules := make(map[string]bool)

	// all require goclean submodules must have version v0.0.0
	for _, require := range modFile.Require {
		// skip non-repo modules
		if !strings.HasPrefix(require.Mod.Path, topModulePath+"/") {
			continue
		}

		// if submodule has non v0.0.0 version, return error
		if require.Mod.Version != "v0.0.0" {
			return fmt.Errorf("%s has submodule %q non v0.0.0", modFilename, require.Mod.Path)
		}

		submodules[require.Mod.Path] = true
	}

	// there must be a replace statement for the goclean submodule
	// in the format
	//
	// replace github.com/krhubert/goclean/pkg/std => ../../pkg/std
	//
	// in this case we care that the replace statement exists
	// and there's no version specified. Path is not important
	// because go tooling handles that for us during test and build.
	for _, replace := range modFile.Replace {
		// skip non-repo modules
		if !submodules[replace.Old.Path] {
			continue
		}

		if replace.Old.Version != "" {
			return fmt.Errorf("%s has submodule %q with replace directive with version %q, please remove the version", modFilename, replace.Old.Path, replace.Old.Version)
		}

		delete(submodules, replace.Old.Path)
	}

	if len(submodules) > 0 {
		// take first submodule as an example
		submodule := ""
		for sub := range submodules {
			submodule = sub
			break
		}

		return fmt.Errorf("%s has %d submodules with missing replace directive, %s", modFilename, len(submodules), submodule)
	}
	return nil
}
