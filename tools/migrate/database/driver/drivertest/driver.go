package drivertest

import (
	"context"
	"time"

	"github.com/krhubert/goclean/tools/migrate/database/driver"
)

type MemoryDriver struct {
	migrations map[int64]*driver.Migration
}

func NewMemoryDriver() *MemoryDriver {
	return &MemoryDriver{
		migrations: make(map[int64]*driver.Migration),
	}
}

func (d *MemoryDriver) SetupTable(ctx context.Context, db driver.DBTxConn) error {
	return nil
}

func (d *MemoryDriver) Lock(ctx context.Context, db driver.DBTxConn) error {
	return nil
}

func (d *MemoryDriver) Unlock(ctx context.Context, db driver.DBTxConn) error {
	return nil
}

func (d *MemoryDriver) RunMigration(ctx context.Context, db driver.DBTxConn, migration string) error {
	return nil
}

func (d *MemoryDriver) StartMigration(ctx context.Context, db driver.DBTxConn, version int64) error {
	if _, ok := d.migrations[version]; ok {
		return driver.ErrMigrationAlreadyExists
	}

	d.migrations[version] = &driver.Migration{
		Version:   version,
		Direction: driver.Up,
		Ongoing:   true,
		StartedAt: time.Now(),
	}
	return nil
}

func (d *MemoryDriver) FinishMigration(ctx context.Context, db driver.DBTxConn, version int64) error {
	if _, ok := d.migrations[version]; !ok {
		return driver.ErrMigrationNotFound
	}

	d.migrations[version].Ongoing = false
	d.migrations[version].FinishedAt = new(time.Time)
	return nil
}

func (d *MemoryDriver) RollbackMigration(ctx context.Context, db driver.DBTxConn, version int64) error {
	if _, ok := d.migrations[version]; !ok {
		return driver.ErrMigrationNotFound
	}
	d.migrations[version].Ongoing = true
	d.migrations[version].Direction = driver.Down
	return nil
}

func (d *MemoryDriver) RevertMigration(ctx context.Context, db driver.DBTxConn, version int64) error {
	if _, ok := d.migrations[version]; !ok {
		return driver.ErrMigrationNotFound
	}
	if d.migrations[version].Direction != driver.Down {
		return driver.ErrMigrationNotRevertible
	}
	d.migrations[version].Ongoing = false
	d.migrations[version].Direction = driver.Up
	return nil
}

func (d *MemoryDriver) RemoveMigration(ctx context.Context, db driver.DBTxConn, version int64) error {
	if _, ok := d.migrations[version]; !ok {
		return driver.ErrMigrationNotFound
	}
	delete(d.migrations, version)
	return nil
}

func (d *MemoryDriver) GetMigrations(ctx context.Context, db driver.DBTxConn) ([]driver.Migration, error) {
	return nil, nil
}

func (d *MemoryDriver) Drop(ctx context.Context, db driver.DBTxConn) error {
	return nil
}
