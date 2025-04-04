package basegatewaytest

import (
	"context"
)

// UnitOfWorkStubNop is a stub implementation of [baseusecase.UnitOfWork]
// that has no effect.
type UnitOfWorkStubNop struct{}

// NewUnitOfWorkStubNop returns a unit of work stub that does nothing.
func NewUnitOfWorkStubNop() UnitOfWorkStubNop {
	return UnitOfWorkStubNop{}
}

func (UnitOfWorkStubNop) Execute(ctx context.Context, fn func() error) error { return nil }
func (UnitOfWorkStubNop) Begin(ctx context.Context) error                    { return nil }
func (UnitOfWorkStubNop) Commit(ctx context.Context) error                   { return nil }
func (UnitOfWorkStubNop) Rollback(ctx context.Context) error                 { return nil }

// UnitOfWorkStubErr is a stub implementation of [baseusecase.UnitOfWork]
// which always returns an error.
type UnitOfWorkStubErr struct {
	err error
}

// NewUnitOfWorkStubError returns a unit of work stub that always
// returns the given error.
func NewUnitOfWorkStubErr(err error) UnitOfWorkStubErr {
	return UnitOfWorkStubErr{err: err}
}

func (uow UnitOfWorkStubErr) Execute(ctx context.Context, fn func() error) error { return uow.err }
func (uow UnitOfWorkStubErr) Begin(ctx context.Context) error                    { return uow.err }
func (uow UnitOfWorkStubErr) Commit(ctx context.Context) error                   { return uow.err }
func (uow UnitOfWorkStubErr) Rollback(ctx context.Context) error                 { return uow.err }
