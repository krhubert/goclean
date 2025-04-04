package golden

import (
	"bytes"
	"embed"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/krhubert/goclean/pkg/std/assert"
)

//go:embed testdata/*.golden* testdata/a/*.golden*
var testdataFS embed.FS

type suite struct {
	tw    *testReaderWriter
	t     *tb
	saved writeReadFileFS
}

func (s *suite) Setup(t *testing.T) {
	s.tw = newTestReaderWriter()
	s.t = &tb{TB: t}

	// save the original readerWriter and set the new one.
	s.saved = readerWriter
	readerWriter = s.tw
	*update = true
}

func (s *suite) Teardown(t *testing.T) {
	readerWriter = s.saved
	*update = false
}

func TestWrite(t *testing.T) {
	t.Run("Update is false by default", func(t *testing.T) {
		assert.False(t, Update())
	})

	t.Run("no write on update flag is false", func(t *testing.T) {
		Write(t, "/dev/null", nil)
	})

	t.Run("invalid file name", func(t *testing.T) {
		suite := assert.Setup[suite](t)
		Write(suite.t, "?", []byte(""))
		assert.True(t, suite.t.failed)
	})

	t.Run("exceeds maximum size", func(t *testing.T) {
		suite := assert.Setup[suite](t)
		data := bytes.Repeat([]byte("a"), 16*1024+1)
		Write(suite.t, "data", data)
		assert.True(t, suite.t.failed)
	})
}

var compareTests = []struct {
	file string
	data []byte
	err  bool
}{
	{
		file: "",
		err:  true,
	},

	{
		file: "data",
		data: []byte("data"),
	},
	{
		file: "testdata/data",
		data: []byte("data"),
	},
	{
		file: "data.golden",
		data: []byte("data"),
	},
	{
		file: "data",
		data: []byte("-"),
		err:  true,
	},

	{
		file: "a/data",
		data: []byte("adata"),
	},
	{
		file: "testdata/a/data",
		data: []byte("adata"),
	},
	{
		file: "a/data.golden",
		data: []byte("adata"),
	},
	{
		file: "a/data",
		data: []byte("-"),
		err:  true,
	},

	{
		file: "data.txt",
		data: []byte("datatxt"),
	},
	{
		file: "testdata/data.txt",
		data: []byte("datatxt"),
	},
	{
		file: "testdata/data.golden.txt",
		data: []byte("datatxt"),
	},
	{
		file: "data.txt",
		data: []byte("-"),
		err:  true,
	},

	{
		file: "?",
		err:  true,
	},
}

func TestCompare(t *testing.T) {
	for _, tt := range compareTests {
		t.Run(tt.file, func(t *testing.T) {
			suite := assert.Setup[suite](t)
			if !tt.err {
				Write(t, tt.file, tt.data)
			}

			Compare(suite.t, tt.file, tt.data)
			assert.Equal(t, tt.err, suite.t.failed)
		})
	}
}

func TestCompareFS(t *testing.T) {
	for _, tt := range compareTests {
		t.Run(tt.file, func(t *testing.T) {
			suite := assert.Setup[suite](t)

			CompareFS(suite.t, testdataFS, tt.file, tt.data)
			assert.Equal(t, tt.err, suite.t.failed)
		})
	}
}

type tb struct {
	testing.TB
	failed bool
}

func (atb *tb) Fatalf(format string, a ...any) {
	atb.failed = true
}

type testReaderWriter struct {
	mapFS fstest.MapFS
}

func newTestReaderWriter() *testReaderWriter {
	return &testReaderWriter{
		mapFS: make(fstest.MapFS),
	}
}

func (tw *testReaderWriter) WriteFile(name string, data []byte, perm os.FileMode) error {
	if name == "testdata/?.golden" {
		return os.ErrInvalid
	}

	tw.mapFS[name] = &fstest.MapFile{
		Data: data,
		Mode: perm,
	}
	return nil
}

func (tw *testReaderWriter) ReadFile(name string) ([]byte, error) {
	file, ok := tw.mapFS[name]
	if !ok {
		return nil, os.ErrNotExist
	}
	return file.Data, nil
}

func (tw *testReaderWriter) ReadFileFS(f fs.FS, name string) ([]byte, error) {
	b, err := fs.ReadFile(testdataFS, name)
	return b, err
}
