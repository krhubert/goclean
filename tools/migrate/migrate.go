package migrate

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"

	"github.com/krhubert/goclean/tools/migrate/config"
	"github.com/krhubert/goclean/tools/migrate/database"
	"github.com/krhubert/goclean/tools/migrate/database/dialect"
	"github.com/krhubert/goclean/tools/migrate/database/dialect/postgres"
	"github.com/krhubert/goclean/tools/migrate/database/driver"
)

type Migrate struct {
	driver driver.Driver
	db     *database.DB
	cfg    *config.Config
}

func New(db *sql.DB, cfg *config.Config) (*Migrate, error) {
	dbm, err := database.New(context.Background(), db)
	if err != nil {
		return nil, err
	}

	return &Migrate{
		driver: getDriver(cfg),
		cfg:    cfg,
		db:     dbm,
	}, nil
}

func Open(ctx context.Context, cfg *config.Config) (*Migrate, error) {
	db, err := database.Open(ctx, cfg.DSN)
	if err != nil {
		return nil, err
	}

	return &Migrate{
		driver: getDriver(cfg),
		db:     db,
		cfg:    cfg,
	}, nil
}

func getDriver(cfg *config.Config) driver.Driver {
	switch cfg.Dialect {
	case dialect.Postgres:
		return postgres.New(
			postgres.Config{
				Schema: cfg.Schema,
				Table:  cfg.Table,
				LockId: cfg.LockId,
			},
		)
	}
	return nil
}

func (m *Migrate) Up(ctx context.Context, migfs fs.FS, version int64) (err error) {
	if err := m.driver.SetupTable(ctx, m.db); err != nil {
		return err
	}

	sqlMigrations, err := ReadSqlMigrations(migfs)
	if err != nil {
		return err
	}
	_ = sqlMigrations

	if m.cfg.Lock {
		if err := m.driver.Lock(ctx, m.db); err != nil {
			return err
		}
		defer func() {
			if err1 := m.driver.Unlock(ctx, m.db); err1 != nil {
				err = errors.Join(err, err1)
			}
		}()
	}

	migrations, err := m.driver.GetMigrations(ctx, m.db)
	if err != nil {
		return err
	}

	sqlMigrations, err = findUpCandidates(
		sqlMigrations,
		migrations,
		version,
		m.cfg.ApplyOutOfOrder,
	)
	if err != nil {
		return err
	}

	for _, sqlMigration := range sqlMigrations {
		if err := m.driver.StartMigration(ctx, m.db, sqlMigration.Version); err != nil {
			return err
		}

		if err := m.driver.RunMigration(ctx, m.db, sqlMigration.Up); err != nil {
			err1 := m.driver.RemoveMigration(ctx, m.db, sqlMigration.Version)
			return errors.Join(err, err1)
		}

		if err := m.driver.FinishMigration(ctx, m.db, sqlMigration.Version); err != nil {
			return err
		}
	}

	return nil
}

func (m *Migrate) Down(ctx context.Context, migfs fs.FS, version int64) (err error) {
	if err := m.driver.SetupTable(ctx, m.db); err != nil {
		return err
	}

	sqlMigrations, err := ReadSqlMigrations(migfs)
	if err != nil {
		return err
	}
	_ = sqlMigrations

	if m.cfg.Lock {
		if err := m.driver.Lock(ctx, m.db); err != nil {
			return err
		}
		defer func() {
			if err1 := m.driver.Unlock(ctx, m.db); err1 != nil {
				err = errors.Join(err, err1)
			}
		}()
	}

	migrations, err := m.driver.GetMigrations(ctx, m.db)
	if err != nil {
		return err
	}

	sqlMigrations = findDownCandidates(
		sqlMigrations,
		migrations,
		version,
	)

	for _, sqlMigration := range sqlMigrations {
		if err := m.driver.RollbackMigration(ctx, m.db, sqlMigration.Version); err != nil {
			return err
		}

		if err := m.driver.RunMigration(ctx, m.db, sqlMigration.Down); err != nil {
			err1 := m.driver.RevertMigration(ctx, m.db, sqlMigration.Version)
			return errors.Join(err, err1)
		}

		if err := m.driver.RemoveMigration(ctx, m.db, sqlMigration.Version); err != nil {
			return err
		}
	}

	return nil
}

func (m *Migrate) Drop(ctx context.Context) error {
	return m.driver.Drop(ctx, m.db)
}
