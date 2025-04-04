package wrapy

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/krhubert/goclean/pkg/std/assert"
)

func TestNew(t *testing.T) {
	err := New("err")
	serr := assert.TypeAssert[*stackError](t, err)
	assert.Len(t, serr.pcs, 1)
}

func TestJoin(t *testing.T) {
	err := Join(nil)
	assert.Nil(t, err)

	err = Join(New("err"))
	serr := assert.TypeAssert[*stackError](t, err)
	assert.Len(t, serr.pcs, 1)
}

func TestErrorf(t *testing.T) {
	t.Run("0 %w verb", func(t *testing.T) {
		err := Errorf("err")
		serr := assert.TypeAssert[*stackError](t, err)
		assert.Zero(t, serr.err)
		assert.Equal(t, serr.msg, "err")
		assert.Len(t, serr.pcs, 1)
	})

	t.Run("1 %w verb", func(t *testing.T) {
		e1 := &testTextError{msg: "e1"}
		err := Errorf("%w", e1)
		serr := assert.TypeAssert[*stackError](t, err)
		assert.True(t, Unwrap(serr.err) == e1)
		assert.Zero(t, serr.msg)
		assert.Len(t, serr.pcs, 1)
	})

	t.Run("1+ %w verb", func(t *testing.T) {
		e1 := &testTextError{msg: "e1"}
		e2 := &testTextError{msg: "e2"}
		err := Errorf(" %w %w", e1, e2)
		serr := assert.TypeAssert[*stackError](t, err)
		errs := Unwraps(serr.err)
		assert.Len(t, errs, 2)
		assert.True(t, errs[0] == e1)
		assert.True(t, errs[1] == e2)
		assert.Zero(t, serr.msg)
		assert.Len(t, serr.pcs, 1)
	})
}

func TestWrap(t *testing.T) {
	assert.Nil(t, Wrap(nil))

	err := Wrap(&testTextError{msg: "err"})
	serr := assert.TypeAssert[*stackError](t, err)
	assert.Len(t, serr.pcs, 1)
	assert.Equal(t, serr.Error(), "err")
}

func TestWrapf(t *testing.T) {
	t.Run("Wrapf with empty message", func(t *testing.T) {
		e1 := New("e1")
		err := Wrapf(e1, "")
		assert.Equal(t, err.Error(), "e1")

		serr := assert.TypeAssert[*stackError](t, err)
		assert.Len(t, serr.pcs, 1)
		assert.Equal(t, serr.msg, "")

		serr = assert.TypeAssert[*stackError](t, serr.err)
		assert.Equal(t, serr.msg, "e1")
	})

	t.Run("Wrapf with message", func(t *testing.T) {
		e1 := New("e1")
		err := Wrapf(e1, "e2")
		assert.Equal(t, err.Error(), "e1: e2")

		serr := assert.TypeAssert[*stackError](t, err)
		assert.Len(t, serr.pcs, 1)
		assert.Equal(t, serr.msg, "e2")

		serr = assert.TypeAssert[*stackError](t, serr.err)
		assert.Equal(t, serr.msg, "e1")
	})

	t.Run("Wrapf with error", func(t *testing.T) {
		e1 := New("e1")
		e2 := &testTextError{msg: "e2"}
		err := Wrapf(e1, "%w", e2)
		assert.Equal(t, err.Error(), "e1\ne2")

		serr := assert.TypeAssert[*stackError](t, err)
		assert.Len(t, serr.pcs, 1)
		assert.Equal(t, serr.msg, "")

		jerr := assert.TypeAssert[*joinError](t, serr.err)
		assert.Len(t, jerr.errs, 2)
		assert.True(t, jerr.errs[0] == e1)
		assert.True(t, Unwrap(jerr.errs[1]) == e2)
	})

	t.Run("Wrapf with errors", func(t *testing.T) {
		e1 := New("e1")
		e2 := &testTextError{msg: "e2"}
		e3 := &testTextError{msg: "e3"}
		err := Wrapf(e1, "%w: %w", e2, e3)
		assert.Equal(t, err.Error(), "e1\ne2: e3")

		serr := assert.TypeAssert[*stackError](t, err)
		assert.Len(t, serr.pcs, 1)
		assert.Equal(t, serr.msg, "")

		jerr := assert.TypeAssert[*joinError](t, serr.err)
		assert.Len(t, jerr.errs, 2)
		assert.True(t, jerr.errs[0] == e1)

		uerr := Unwraps(jerr.errs[1])
		assert.Len(t, uerr, 2)
		assert.True(t, uerr[0] == e2)
		assert.True(t, uerr[1] == e3)
	})
}

func TestCause(t *testing.T) {
	e1 := New("e1")
	e2a := &testTextError{msg: "e2.a"}
	e2b := &testTextError{msg: "e2.b"}
	e2 := Join(e2a, e2b)
	e3 := Wrapf(e1, "e3: %w %w", e1, e2)

	tests := []struct {
		err  error
		want error
	}{
		{nil, nil},
		{e1, e1},
		{e2, e2a},
		{&testError{e: e1}, e1},
		{e3, e1},
	}
	for _, tt := range tests {
		cause := Cause(tt.err)
		assert.True(t, cause == tt.want)
	}
}

func TestUnwrap(t *testing.T) {
	e1 := New("e1")
	e2 := &testError{e: e1}

	tests := []struct {
		err  error
		want error
	}{
		{nil, nil},
		{&testError{e: nil}, nil},
		{e1, nil},
		{e2, e1},
		{&testError{e: e2}, e2},
	}
	for _, tt := range tests {
		assert.False(t, Unwrap(tt.err) != tt.want)
	}
}

func TestFrames(t *testing.T) {
	// make sure trace can be retrieved from an error
	// that is wrapped with other errors
	err := fmt.Errorf("%w", New("err"))
	frames := Frames(err)
	assert.Len(t, frames, 1)

	file := filepath.Base(frames[0].File)
	assert.Equal(t, file, "wrapy_test.go")

	funcName := frames[0].Function
	assert.True(t, strings.HasSuffix(funcName, ".TestFrames"))

	assert.Empty(t, Frames(nil))
}

func TestPCsAndFrames(t *testing.T) {
	err := fmt.Errorf("%w", Wrap(fmt.Errorf("wrap: %w", New("err"))))
	pcs := PCs(err)
	assert.Len(t, pcs, 2)

	frames := Frames(err)
	assert.Len(t, frames, 2)
}

func TestFormat(t *testing.T) {
	err := Join(fooerr(), barerr())

	t.Run("%+v", func(t *testing.T) {
		msg := fmt.Sprintf("%+v", err)

		lines := strings.Split(msg, "\n")
		assert.Len(t, lines, 9)
		assert.Equal(t, lines[0], "foo")
		assert.Equal(t, lines[1], "bar")
		assert.Empty(t, lines[2])
	})

	t.Run("%v", func(t *testing.T) {
		msg := fmt.Sprintf("%v", err)
		assert.Equal(t, msg, "foo\nbar")
	})
}

func TestFormatErrorCycle(t *testing.T) {
	err1 := &testError{}
	err2 := &testError{e: err1}
	err1.e = err2

	err := Join(err1, err2)
	_ = fmt.Sprintf("%+v", err)
}

func TestStackErrorStackFrames(t *testing.T) {
	err := assert.TypeAssert[*stackError](t, New("err"))
	_, file, line, ok := runtime.Caller(0)
	if !ok {
		return
	}

	stack := err.StackFrames()
	assert.Len(t, stack, 1)

	frame, more := runtime.CallersFrames(stack).Next()
	assert.False(t, more)

	assert.Equal(t, frame.File, file)
	assert.Equal(t, frame.Line, line-1)
}

func TestStackErrorMarshalText(t *testing.T) {
	e := assert.TypeAssert[*stackError](t, New("err"))

	b, err := e.MarshalText()
	assert.NoError(t, err)
	assert.Equal(t, b, fmt.Appendf(nil, "%+v", e))
}

func TestStackErrorMarshalJSON(t *testing.T) {
	err := New("err")
	b, err := json.Marshal(err)
	assert.Nil(t, err)

	m := make(map[string]any)
	err = json.Unmarshal(b, &m)
	assert.NoError(t, err)
	assert.Len(t, m, 2)
	assert.Equal(t, m["error"], "err")
	stacktrace := assert.TypeAssert[[]any](t, m["stacktrace"])
	assert.Len(t, stacktrace, 1)
}

// test errors

type testError struct{ e error }

func (e *testError) Error() string { return "testError" }
func (e *testError) Unwrap() error { return e.e }

type testTextError struct{ msg string }

func (e *testTextError) Error() string { return e.msg }

func fooerr() error {
	return New("foo")
}

func barerr() error {
	return Errorf("bar")
}
