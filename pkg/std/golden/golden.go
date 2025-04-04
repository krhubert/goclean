// Package golden provides utilities for managing golden files in tests.
//
// Golden files are used to store expected output for tests, allowing
// for easy comparison of actual output against expected results.
//
// Functions inside this package automatically handle file renaming
// based on given conventions:
//
// - file ends with `.golden.{ext}` or `.golden`
// - testdata dir is added at the beginning of path
// - path must not have ".." segments otherwise test is marked as failed
//
// When calling golden functions you can include the `.golden` suffix/extension
// in the file name or not. If the file name does not have the `.golden` suffix,
// the functions will automatically add it.
//
// The same rule applies to the testdata directory expected in the file path.
//
// If the file name does not follow the conventions, all functions
// automatically adds the `.golden` suffix to the file name.
//
// This is an opinionated approach and if a package has different conventions,
// it is recommended to implement own logic for handling golden files.
package golden

import (
	"bytes"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/krhubert/goclean/pkg/ext/filepathx"

	"github.com/krhubert/goclean/pkg/std/unitconv"
)

// update is a flag that indicates whether golden files should be updated.
// If set to true, the golden files will be updated with the new data.
var update = flag.Bool("update", false, "update golden files")

func init() {
	if !testing.Testing() {
		panic("use of golden package is disallowed in non-testing code")
	}
}

// Ensure that the flags are parsed only once.

// writeReadFileFS is an interface that defines methods for
// reading and writing files and fs.
//
// It combines the functionality of [fs.ReadFile], [os.ReadFile] and
// [os.WriteFile] functions, allowing for both reading and writing
// files in a file system. This interface is used to abstract
// the file system operations, making it easier to test and mock
// file operations in tests.
type writeReadFileFS interface {
	// [os.ReadFile]
	ReadFile(name string) ([]byte, error)

	// [os.WriteFile]
	WriteFile(name string, data []byte, perm os.FileMode) error

	// [fs.ReadFile]
	ReadFileFS(f fs.FS, name string) ([]byte, error)
}

// writer is the function used to write golden files.
// It is replaced with a custom function for testing purposes.
type writeRead struct{}

func (writeRead) WriteFile(name string, data []byte, perm os.FileMode) error {
	return os.WriteFile(name, data, perm)
}

func (writeRead) ReadFile(name string) ([]byte, error) {
	return os.ReadFile(name)
}

func (w writeRead) ReadFileFS(f fs.FS, name string) ([]byte, error) {
	return fs.ReadFile(f, name)
}

// readerWriter is the variable that holds the actual
// implementation of file reading and writing.
var readerWriter writeReadFileFS = writeRead{}

// Update returns the value of the `-update` flag,
// indicating that golden files should be updated or not.
func Update() bool {
	// Catch code that calls this from TestMain without first calling flag.Parse.
	if !flag.Parsed() {
		panic("golden: Update called before Parse")
	}

	return *update
}

// maxSize is the maximum size of the golden file.
// If the file exceeds this size, it will not be written to disk
// and test will fail.
//
// 16KB is an upper limit for golden files. if possible,
// golden files should be as small as possible.
const MaxGoldenSize = 16 * 1024

// Write writes the data the specified golden file,
// only if the update flag is set to true.
//
// If -update is not set to true, this function has no effect.
//
// -readonly flag is used to indicate that golden files should not be updated.
// If set to true, the function marks the test as failed if the golden file
// does not match the data.
//
// If the file size exceeds [MaxGoldenSize], the function will not write
// the file and will mark the test as failed.
func Write(t testing.TB, file string, data []byte) {
	t.Helper()

	if !*update {
		return
	}

	file = goldenName(t, file)
	if len(data) > MaxGoldenSize {
		t.Fatalf(
			"golden file %q exceeds maximum size of %s > %s (delta: %s)",
			file, unitconv.Size(len(data)), unitconv.Size(MaxGoldenSize),
			unitconv.Size(len(data)-MaxGoldenSize),
		)
	}

	if err := readerWriter.WriteFile(file, data, 0o644); err != nil {
		t.Fatalf("failed to update golden file %q: %v", file, err)
	}
}

// Compare checks if the provided byte slice matches
// the contents of the golden file.
func Compare(t testing.TB, file string, data []byte) {
	t.Helper()

	want := Read(t, file)
	if !bytes.Equal(data, want) {
		t.Fatalf("mismatch in golden file %q", file)
	}
}

// CompareFS checks if the provided byte slice matches
// the contents of the golden file in the provided filesystem.
func CompareFS(t testing.TB, f fs.FS, file string, data []byte) {
	t.Helper()

	want := ReadFS(t, f, file)
	if !bytes.Equal(data, want) {
		t.Fatalf("mismatch in golden file %q: %q <> %q", file, data, want)
	}
}

// ReadFile reads the named file and returns the contents.
func Read(t testing.TB, file string) []byte {
	t.Helper()

	file = goldenName(t, file)
	data, err := readerWriter.ReadFile(file)
	if err != nil {
		t.Fatalf("failed to read golden file %q: %v", file, err)
	}
	return data
}

// ReadFile reads the named file from the file system fs
// and returns its contents.
func ReadFS(t testing.TB, f fs.FS, file string) []byte {
	t.Helper()

	file = goldenName(t, file)
	data, err := readerWriter.ReadFileFS(f, file)
	if err != nil {
		t.Fatalf("failed to read golden file %q: %v", file, err)
	}
	return data
}

// goldenName checks if the file follows the naming conventions
// for golden files and returns the appropriate file name.
func goldenName(t testing.TB, file string) string {
	t.Helper()

	file = filepath.Clean(file)

	if file == "" {
		t.Fatal("golden file name cannot be empty")
	}

	// check if file is under testdata directory
	segments := filepathx.SplitSegments(file)

	underTestData := false
	for i := len(segments) - 1; i >= 0; i-- {
		if segments[i] == "testdata" {
			underTestData = true
			break
		}
	}

	if !underTestData {
		file = filepath.Join("testdata", file)
	}

	ext := filepath.Ext(file)
	if ext == ".golden" {
		// already has .golden extension
		return file
	}

	file = strings.TrimSuffix(file, ext)
	if strings.HasSuffix(file, ".golden") {
		// already has .golden suffix
		return file + ext
	}

	// there's no .golden suffix, let's add it
	return file + ".golden" + ext
}
