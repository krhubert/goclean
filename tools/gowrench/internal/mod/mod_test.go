package mod

import (
	"os"
	"testing"

	"github.com/krhubert/goclean/pkg/std/assert"

	"golang.org/x/mod/modfile"
)

const sampleGoMod = `module github.com/krhubert/goclean

go 1.25

require (
	github.com/krhubert/golean/pkg/std v0.0.0
	github.com/krhubert/golean/tools/gowrench v0.0.0
)`

type suite struct {
	filename string
	modFile  *modfile.File
}

func (s *suite) Setup(t *testing.T) {
	t.Helper()

	file, err := os.CreateTemp(t.TempDir(), "go.mod")
	assert.NoError(t, err)

	_, err = file.WriteString(sampleGoMod)
	assert.NoError(t, err)
	assert.NoError(t, file.Close())

	s.filename = file.Name()

	s.modFile, err = modfile.Parse("go.mod", []byte(sampleGoMod), nil)
	assert.NoError(t, err)
}

func (s *suite) Teardown(t *testing.T) {
	err := os.Remove(s.filename)
	assert.NoError(t, err)
}

func (s *suite) checkGoModFile(t *testing.T, goVersion string) {
	t.Helper()

	data, err := os.ReadFile(s.filename)
	assert.NoError(t, err)

	modFile, err := modfile.Parse(s.filename, data, nil)
	assert.NoError(t, err)
	assert.Equal(t, modFile.Go.Version, goVersion)
}

func TestMain(m *testing.M) {
	verbose = false // Disable verbose output for tests
	exitCode := m.Run()
	os.Exit(exitCode)
}

func TestParseAndUpdateGoModFile(t *testing.T) {
	t.Run("WritesChanges", func(t *testing.T) {
		suite := assert.Setup[suite](t)

		err := updateGoModFile(
			suite.filename,
			suite.modFile,
			"1.23",
		)
		assert.NoError(t, err)

		suite.checkGoModFile(t, "1.23")

		err = updateGoModFile(
			suite.filename,
			suite.modFile,
			"1.23",
		)
		assert.NoError(t, err)
	})

	t.Run("NoChanges", func(t *testing.T) {
		suite := assert.Setup[suite](t)

		err := updateGoModFile(
			suite.filename,
			suite.modFile,
			"1.22",
		)
		assert.NoError(t, err)
		suite.checkGoModFile(t, "1.22")
	})
}
