package filepathx

import (
	"fmt"
	"os"
	"path/filepath"
)

// FindUpFile traverses up the directory tree starting from the given path
// and returns the path to the first file found, or an error if none is found.
//
// On success, it returns the relative path to the file.
func FindUpFile(root string, file string) (string, error) {
	// Convert to absolute path to ensure it can traverse up properly
	absPath, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("xfilepath: failed to get absolute path: %w", err)
	}

	currentPath := absPath
	for {
		// Check if file exists in the current directory
		path := filepath.Join(currentPath, file)
		if _, err := os.Stat(path); err == nil {
			return path, nil
		} else if !os.IsNotExist(err) {
			return "", fmt.Errorf("xfilepath: error checking file %s: %w", path, err)
		}

		// Move up one directory
		parentPath := filepath.Dir(currentPath)

		// If we've reached the root directory, stop searching
		if parentPath == currentPath {
			break
		}

		currentPath = parentPath
	}

	return "", fmt.Errorf("xfilepath: %s %w", file, os.ErrNotExist)
}

// SplitSegments splits a file path into its segments.
// It returns a slice of strings representing the segments of the path.
//
// If the path is empty or represents the current directory (i.e., "."),
// an empty slice is returned.
//
// The path is [filepath.Clean]ed to remove any redundant separators.
func SplitSegments(path string) []string {
	path = filepath.Clean(path) // Clean the path to remove any redundant separators

	segments := make([]string, 0)
	if path == "" || path == "." {
		return segments
	}

	for {
		dir, file := filepath.Split(path)
		if dir == "" {
			segments = append([]string{file}, segments...)
			break
		}
		segments = append([]string{file}, segments...) // Prepend the file to the
		path = filepath.Clean(dir)
	}

	return segments
}
