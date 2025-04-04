// Package wrapy provides functions to create and manipulate errors
// with stack traces. It allows wrapping error and retrieving stack traces
// for debugging purposes.
package wrapy

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"runtime"
)

// New returns an error that formats as the given text with a stack trace.
// Each call to New returns a distinct error value even if the text is identical.
//
// It panics if the message is empty.
func New(msg string) error {
	pc := caller()
	if pc == 0 {
		return &stackError{msg: msg}
	}

	return newStackError(nil, msg, pc)
}

// Join returns an error that wraps the given errors.
// Any nil error values are discarded.
// Join returns nil if every value in errs is nil.
// The error formats as the concatenation of the strings obtained
// by calling the Error method of each element of errs, with a newline
// between each string.
//
// A non-nil error returned by Join implements the Unwrap() []error method.
func Join(errs ...error) error {
	err := join(errs...)
	if err == nil {
		return nil
	}

	pc := caller()
	if pc == 0 {
		return err
	}

	return newStackError(err, "", pc)
}

func join(errs ...error) error {
	n := 0
	for _, err := range errs {
		if err != nil {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	if n == 1 {
		for _, err := range errs {
			if _, ok := err.(interface{ Unwrap() []error }); ok {
				return err
			}
		}
	}

	e := &joinError{
		errs: make([]error, 0, n),
	}
	for _, err := range errs {
		if err != nil {
			e.errs = append(e.errs, err)
		}
	}
	return e
}

// Errorf returns an error that formats according to a format specifier
// with a stack trace.
//
// It uses [fmt.Errorf] to create the actual error.
// It panics if the format is empty.
func Errorf(format string, a ...any) error {
	err := fmt.Errorf(format, a...)

	pc := caller()
	if pc == 0 {
		return err
	}

	// check if %w verb was used in the format string.
	// [fmt.Errorf] returns different types of errors depending on
	// how many %w verbs were used.
	// - 0 %w verbs: returns a simple error without Unwrap method.
	// - 1 %w verb: returns an error that implements Unwrap() error,
	// - >1 %w verbs: returns an error that implements Unwrap() []
	//
	// If the error implements Unwrap, we can unwrap
	// it to get the original error. Otherwise, an error with a message
	// is returned.
	if Unwrap(err) == nil && len(Unwraps(err)) == 0 {
		// no Unwrap method, so return the error with message
		return newStackError(nil, err.Error(), pc)
	}

	return newStackError(err, "", pc)
}

// Wrap returns an error that wraps the given error with a stack trace.
func Wrap(err error) error {
	if err == nil {
		return nil
	}

	pc := caller()
	if pc == 0 {
		return err
	}

	if e, ok := err.(*stackError); ok {
		// If the error is already a *stackError, just append
		// the program counter to the existing stack trace.
		e.pcs = append(e.pcs, pc)
		return e
	}

	return newStackError(err, "", pc)
}

// Wrapf returns an error that wraps the given error with a stack trace.
//
// Wrapf formats according to a format specifier and add more context
// to the error message.
// The error message itself is not modified, only the context is added.
func Wrapf(err error, format string, a ...any) error {
	if err == nil {
		return nil
	}

	e := fmt.Errorf(format, a...)

	pc := caller()
	if pc == 0 {
		// If cannot get the program counter, just return the error.
		// If no message is provided, original error is returned.
		return newStackError(join(err, e), "", pc)
	}

	// same check as for [Errorf], but a slightly action, because
	// there's already an root error.
	if Unwrap(e) == nil && len(Unwraps(e)) == 0 {
		return newStackError(err, e.Error(), pc)
	}

	return newStackError(join(err, e), "", pc)
}

// Cause returns the root cause of the error, which is the first
// error in the chain that is not wrapped by another error.
func Cause(err error) error {
	for {
		switch x := err.(type) {
		case interface{ Unwrap() error }:
			uerr := x.Unwrap()
			if uerr == nil {
				return err
			}
			err = uerr
		case interface{ Unwrap() []error }:
			uerrs := x.Unwrap()
			if len(uerrs) == 0 {
				return err
			}
			uerr := cmp.Or(uerrs...)
			if uerr == nil {
				return err
			}
			err = uerr
		default:
			return err
		}
	}
}

// Unwrap returns the result of calling the Unwrap method on err, if err's
// type contains an Unwrap method returning error.
// Otherwise, Unwrap returns nil.
//
// Unwrap only calls a method of the form "Unwrap() error".
// In particular Unwrap does not unwrap errors returned by [Join].
func Unwrap(err error) error {
	u, ok := err.(interface {
		Unwrap() error
	})
	if !ok {
		return nil
	}
	return u.Unwrap()
}

// Unwraps returns the result of calling the Unwrap []error method on err,
// if err's type contains an Unwrap method returning []error.
// Otherwise, Unwraps returns nil.
func Unwraps(err error) []error {
	u, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return nil
	}
	return u.Unwrap()
}

// PCs returns the trace of all wrapped errors as a slice of program counters.
func PCs(err error) []uintptr {
	var pcs []uintptr
	visitAll(err, func(e *stackError) {
		pcs = append(pcs, e.pcs...)
	})
	return pcs
}

// Frames returns the trace of all wrapped error as a slice of [runtime.Frame].
func Frames(err error) []runtime.Frame {
	return pcs2frames(PCs(err))
}

// stackError is an error that contains a message, error
// and a stack trace.
type stackError struct {
	err error
	msg string
	pcs []uintptr
}

func newStackError(err error, msg string, pc uintptr) *stackError {
	return &stackError{
		err: err,
		msg: msg,
		pcs: []uintptr{pc},
	}
}

// Error returns the error message
func (e *stackError) Error() string {
	if e.err == nil && e.msg == "" {
		panic("wrapy: internal error: stackError has no error and no message")
	}

	if e.err == nil {
		return e.msg
	}
	if e.msg == "" {
		return e.err.Error()
	}
	return e.err.Error() + ": " + e.msg
}

// Unwrap returns the underlying error.
func (e *stackError) Unwrap() error {
	return e.err
}

// Format formats the error according to the format specifier.
// It implements the [fmt.Formatter] interface.
//
// For '%+v' it prints the error message and the stack trace.
// Otherwise fmt formats the error message in its default way.
func (e *stackError) Format(s fmt.State, verb rune) {
	switch {
	case verb == 'v' && s.Flag('+') && !s.Flag('#'):
		// handle only %+v verb, because everything else is handled by fmt.Formatter.
		e.sprintWithStack(s)

	default:
		_, _ = fmt.Fprintf(s, fmt.FormatString(s, verb), e.Error())
	}
}

// StackFrames returns the program counters of the stack error.
//
// There are packages like [sentry-go] that use this method to
// automatically capture stack traces for errors.
//
// There are two return types that errors packages implement:
//
// - []uintptr
// - []runtime.Frame
//
// Whichever is returned, it rather arbitrary choice and packages
// working with errors generally support both.
//
// [sentry-go]: https://github.com/getsentry/sentry-go
func (e *stackError) StackFrames() []uintptr {
	return e.stackFrames()
}

func (e *stackError) stackFrames() []uintptr {
	var pcs []uintptr
	visitAll(e, func(e *stackError) {
		pcs = append(pcs, e.pcs...)
	})
	return pcs
}

// frames returns the stack trace for current *stackError.
// It does not traverse the error chain.
func (e *stackError) frames() []runtime.Frame {
	return pcs2frames(e.pcs)
}

func (e *stackError) sprintWithStack(w io.Writer) {
	_, _ = fmt.Fprintf(w, "%s\n", e.Error())
	visitAll(e, func(e *stackError) {
		for _, frame := range e.frames() {
			_, _ = fmt.Fprintf(w, "\n%s\n\t%s:%d", frame.Function, frame.File, frame.Line)
		}
	})
}

func (e *stackError) MarshalText() ([]byte, error) {
	var buf bytes.Buffer
	e.sprintWithStack(&buf)
	return buf.Bytes(), nil
}

func (e *stackError) MarshalJSON() ([]byte, error) {
	type frame struct {
		Function string `json:"function"`
		File     string `json:"file"`
		Line     int    `json:"line"`
	}

	frames := e.frames()

	stacktrace := make([]frame, len(frames))
	for i, f := range frames {
		stacktrace[i] = frame{
			Function: f.Function,
			File:     f.File,
			Line:     f.Line,
		}
	}

	return json.Marshal(map[string]any{
		"error":      e.Error(),
		"stacktrace": stacktrace,
	})
}

type joinError struct {
	errs []error
}

func (e *joinError) Error() string {
	if len(e.errs) == 1 {
		return e.errs[0].Error()
	}

	b := []byte(e.errs[0].Error())
	for _, err := range e.errs[1:] {
		b = append(b, '\n')
		b = append(b, err.Error()...)
	}
	return string(b)
}

func (e *joinError) Unwrap() []error {
	return e.errs
}

// visitAll calls the given function for each [*stackError] in the error chain.
// It also traverses the error chain recursively, visiting all errors
// that are wrapped by the [*stackError].
func visitAll(err error, fn func(*stackError)) {
	visit(err, make(map[error]struct{}), 0, fn)
}

func visit(err error, seen map[error]struct{}, depth int, fn func(*stackError)) {
	if _, ok := seen[err]; err == nil || ok || depth > 128 {
		return
	}
	seen[err] = struct{}{}

	if e1, ok := err.(*stackError); ok {
		fn(e1)
		visit(e1.err, seen, depth+1, fn)
		return
	}

	switch x := err.(type) {
	case interface{ Unwrap() error }:
		visit(x.Unwrap(), seen, depth+1, fn)
	case interface{ Unwrap() []error }:
		for _, e := range x.Unwrap() {
			visit(e, seen, depth+1, fn)
		}
	}
}

// caller returns the program counter of caller's function.
func caller() uintptr {
	skip := 1 + // runtime.Callers
		1 + // caller
		1 // New,Errorf,Join,Wrap,Wrapf

	var callers [1]uintptr
	n := runtime.Callers(skip, callers[:])
	if n == 0 {
		return 0
	}

	return callers[0]
}

// pcs2frames converts a slice of program counters to [][runtime.Frame].
func pcs2frames(pcs []uintptr) []runtime.Frame {
	if len(pcs) == 0 {
		return nil
	}

	frames := runtime.CallersFrames(pcs)

	out := make([]runtime.Frame, 0, len(pcs))
	for {
		frame, more := frames.Next()
		out = append(out, frame)
		if !more {
			break
		}
	}

	return out
}
