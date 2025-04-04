// This file contains reusable interfaces for use cases in the application.

//go:generate mockgen -package ${GOPACKAGE}mock -source $GOFILE -destination ${GOPACKAGE}mock/mock_${GOFILE}
package baseusecase

import (
	"context"
	"fmt"
	"io"
	"time"
)

// IdGenerator is an interface that provides methods for generating unique IDs.
type IdGenerator interface {
	// Generate generates a new unique ID.
	New() string
}

// Clock provides an interface for getting the current time in UTC.
type Clock interface {
	// Now returns the current time.
	Now() time.Time
}

// Rand is an interface that provides methods for generating random data.
//
// It can be used to generate private IDs, tokens or other random values.
type Rand interface {
	io.Reader
}

// UnitOfWork provides an interface to execute multiple
// operations in a single business transaction.
type UnitOfWork interface {
	// Execute executes the given function in a single business transaction.
	Execute(ctx context.Context, fn func() error) error

	// Begin begins a business transaction.
	Begin(ctx context.Context) error

	// Commit commits a business transaction.
	Commit(ctx context.Context) error

	// Rollback rolls back a business transaction.
	Rollback(ctx context.Context) error
}

// UowExecute2 is a helper that executes a business transaction
// and returns the result and error.
//
// NOTE: currently go does not support generics in methods.
// Once this feature is available, this function can be moved
// to the UnitOfWork interface.
func UowExecute2[Out any](
	ctx context.Context,
	uow UnitOfWork,
	fn func() (Out, error),
) (out Out, err error) {
	if err := uow.Execute(ctx, func() error {
		out, err = fn()
		if err != nil {
			return err
		}
		return nil
	}); err != nil {
		return out, fmt.Errorf("unit of work execution failed: %w", err)
	}
	return out, nil
}

// UowExecute3 is a helper that executes a business transaction.
func UowExecute3[Out1, Out2 any](
	ctx context.Context,
	uow UnitOfWork,
	fn func() (Out1, Out2, error),
) (out1 Out1, out2 Out2, err error) {
	if err := uow.Execute(ctx, func() error {
		out1, out2, err = fn()
		if err != nil {
			return err
		}
		return nil
	}); err != nil {
		return out1, out2, fmt.Errorf("unit of work execution failed: %w", err)
	}
	return out1, out2, nil
}
