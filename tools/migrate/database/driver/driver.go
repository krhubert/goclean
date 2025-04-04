package driver

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// DBTxConn is an interface for common methods in
// *sql.DB, *sql.Tx and *sql.Conn.
type DBTxConn interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

var (
	_ DBTxConn = (*sql.DB)(nil)
	_ DBTxConn = (*sql.Tx)(nil)
	_ DBTxConn = (*sql.Conn)(nil)
)

// Direction is the type for migration direction.
type Direction string

const (
	Up   Direction = "UP"
	Down Direction = "DOWN"
)

// Migration is the struct that represents a single migration.
type Migration struct {
	// Version is the version of the migration.
	Version int64

	// Direction is the direction of the migration.
	Direction Direction

	// Ongoing is the flag that indicates if the migration is ongoing.
	Ongoing bool

	// StartedAt is the time when the migration started.
	StartedAt time.Time

	// FinishedAt is the time when the migration finished.
	FinishedAt *time.Time
}

// Errors.
var (
	ErrMigrationTableInvalidSchema = errors.New("migration table already exists with invalid schema")
	ErrLocked                      = errors.New("can't acquire lock for migration")
	ErrNotLocked                   = errors.New("can't unlock for migration, not locked")
	ErrMigrationAlreadyExists      = errors.New("migration already exists")
	ErrMigrationNotFound           = errors.New("migration does not exist")
	ErrMigrationNotRevertible      = errors.New("migration is not revertible")
)

// Driver is the interface that must be implemented by a database driver.
type Driver interface {
	// SetupTable creates the migration and lock table in the database.
	SetupTable(ctx context.Context, db DBTxConn) error

	// Lock acquires a database lock to make sure that only one instance of the
	// migration is running at a time.
	Lock(ctx context.Context, db DBTxConn) error

	// Unlock releases the database lock.
	Unlock(ctx context.Context, db DBTxConn) error

	// RunMigration applies the migration to the database.
	RunMigration(ctx context.Context, db DBTxConn, migration string) error

	// StartMigration initializes the up migration.
	StartMigration(ctx context.Context, db DBTxConn, version int64) error

	// FinishMigration finalizes the up migration.
	FinishMigration(ctx context.Context, db DBTxConn, version int64) error

	// RollbackMigration initializes the down migration.
	RollbackMigration(ctx context.Context, db DBTxConn, version int64) error

	// RevertMigration reverts down migration to the up state.
	RevertMigration(ctx context.Context, db DBTxConn, version int64) error

	// RemoveMigration removes the migration from the database.
	RemoveMigration(ctx context.Context, db DBTxConn, version int64) error

	// GetMigrations returns the list of migrations from the database in descending order.
	GetMigrations(ctx context.Context, db DBTxConn) ([]Migration, error)

	// Drop removes the migration table from the database.
	Drop(ctx context.Context, db DBTxConn) error
}
