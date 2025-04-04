package gomod

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// GoModFile returns the path to the go.mod file for a given location.
// It accepts "./..." as a relative path and returns the absolute path to the go.mod file.
func GoModFile(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		path = filepath.Clean(path)
	}

	currentDir := path
	if fi, err := os.Stat(currentDir); err != nil || !fi.IsDir() {
		currentDir = filepath.Dir(currentDir)
	}

	for {
		modFile := filepath.Join(currentDir, "go.mod")
		if fi, err := os.Stat(modFile); err == nil && !fi.IsDir() {
			return modFile, nil
		}

		parent := filepath.Dir(currentDir)
		if parent == currentDir || parent == "" {
			break
		}

		currentDir = parent
	}

	return "", nil
}

func GoModEnv() (string, error) {
	cmd := exec.Command("go", "env", "GOMOD")

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get GOMOD: %w", err)
	}
	return string(out), nil
}
