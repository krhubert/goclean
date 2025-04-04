package basegateway

import (
	"context"
	"fmt"

	"github.com/krhubert/goclean/services/internal/baseusecase"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PgxUnitOfWork implements methods for a single business transaction
// execution inside a context using pgx and PostgreSQL.
//
// It is not safe for concurrent use by multiple goroutines.
type PgxUnitOfWork struct {
	pool *pgxpool.Pool
}

var _ baseusecase.UnitOfWork = PgxUnitOfWork{}

// New returns a new UnitOfWork that is responsible for
// managing a business transaction in the context.
func NewPgxUnitOfWork(pool *pgxpool.Pool) PgxUnitOfWork {
	return PgxUnitOfWork{
		pool: pool,
	}
}

// WithPgxUnitOfWork returns a new context with a [PgxUnitOfWork] initialized.
// It returns a function that should be called to release the resources.
func (uow PgxUnitOfWork) WithPgxUnitOfWork(ctx context.Context) (context.Context, func() error) {
	if ctx.Value(pgxUnitOfWorkValue{}) != nil {
		panic("basegateway: PgxUnitOfWork already exists in context")
	}

	uowv := &pgxUnitOfWorkValue{
		pool: uow.pool,
	}

	ctx = context.WithValue(
		ctx,
		pgxUnitOfWorkCtxKey{},
		uowv,
	)

	return ctx, uowv.release
}

// Begin starts a new postgresql transaction.
func (uow PgxUnitOfWork) Begin(ctx context.Context) error {
	uowv := pgxUnitOfWorkCtxValue(ctx)
	if err := uowv.Begin(ctx); err != nil {
		return fmt.Errorf("unitofwork: failed to begin the transaction: %w", err)
	}
	return nil
}

// Commit commits a postgresql transaction.
func (uow PgxUnitOfWork) Commit(ctx context.Context) error {
	uowv := pgxUnitOfWorkCtxValue(ctx)
	if err := uowv.Commit(ctx); err != nil {
		return fmt.Errorf("unitofwork: failed to commit the transaction: %w", err)
	}
	return nil
}

// Rollback rolls back a postgresql transaction.
func (uow PgxUnitOfWork) Rollback(ctx context.Context) error {
	uowv := pgxUnitOfWorkCtxValue(ctx)
	if err := uowv.Rollback(ctx); err != nil {
		return fmt.Errorf("unitofwork: failed to rollback the transaction: %w", err)
	}
	return nil
}

// Execute executes a function in a postgresql transaction.
func (uow PgxUnitOfWork) Execute(ctx context.Context, fn func() error) error {
	uowv := pgxUnitOfWorkCtxValue(ctx)
	if err := uowv.ExecuteInTx(ctx, fn); err != nil {
		return fmt.Errorf("unitofwork: failed to execute the transaction: %w", err)
	}
	return nil
}

// pgxUnitOfWorkCtxKey is the context key for [PgxUnitOfWork].
type pgxUnitOfWorkCtxKey struct{}

type pgxUnitOfWorkValue struct {
	// pgx connection pool.
	pool *pgxpool.Pool

	// stack of active transactions.
	tx []*pgx.Tx
}

func pgxUnitOfWorkCtxValue(ctx context.Context) *pgxUnitOfWorkValue {
	v, ok := ctx.Value(pgxUnitOfWorkCtxKey{}).(*pgxUnitOfWorkValue)
	if !ok {
		panic("basegateway: pgx unitofwork not exists in context")
	}
	return v
}

func (uowv *pgxUnitOfWorkValue) Begin(context.Context) (err error) {
	return nil
}

func (uowv *pgxUnitOfWorkValue) Commit(context.Context) (err error) {
	return nil
}

func (uowv *pgxUnitOfWorkValue) Rollback(context.Context) (err error) {
	return nil
}

func (uowv *pgxUnitOfWorkValue) ExecuteInTx(ctx context.Context, fn func() error) error {
	if err := uowv.Begin(ctx); err != nil {
		return err
	}

	if err := fn(); err != nil {
		if err1 := uowv.Rollback(ctx); err1 != nil {
			return fmt.Errorf("%w: %s", err, err1)
		}
		return err
	}

	if err := uowv.Commit(ctx); err != nil {
		if err1 := uowv.Rollback(ctx); err1 != nil {
			return fmt.Errorf("%w: %s", err, err1)
		}
		return err
	}

	return nil
}

func (uowv *pgxUnitOfWorkValue) release() (err error) {
	return nil
}
