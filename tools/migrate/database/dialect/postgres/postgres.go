package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/krhubert/goclean/tools/migrate/database/driver"
)

type Config struct {
	// Migration schema
	Schema string

	// Migration table
	Table string

	LockId int64
}

type Postgres struct {
	tablename string
	lockId    int64
}

var _ driver.Driver = &Postgres{}

func New(config Config) *Postgres {
	return &Postgres{
		tablename: quoteIdentifier(config.Schema) + "." + quoteIdentifier(config.Table),
		lockId:    config.LockId,
	}
}

func (p *Postgres) SetupTable(ctx context.Context, db driver.DBTxConn) error {
	query := fmt.Sprintf(`
		create table if not exists %s (
			version bigint not null primary key,
			direction text not null check (direction in ('UP', 'DOWN')),
			ongoing boolean not null,
			started_at timestamp not null default current_timestamp,
			finished_at timestamp
		)
	`, p.tablename)

	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("failed to create migration table %s: %w", p.tablename, err)
	}

	return nil
}

func (p *Postgres) Lock(ctx context.Context, db driver.DBTxConn) error {
	query := "select pg_advisory_lock($1)"
	if _, err := db.ExecContext(ctx, query, p.lockId); err != nil {
		return fmt.Errorf("postgres: failed to acquire lock: %w", err)
	}

	return nil
}

func (p *Postgres) Unlock(ctx context.Context, db driver.DBTxConn) error {
	query := "select pg_advisory_unlock($1)"
	if _, err := db.ExecContext(ctx, query, p.lockId); err != nil {
		return fmt.Errorf("postgres: failed to release lock: %w", err)
	}

	return nil
}

func (p *Postgres) RunMigration(ctx context.Context, db driver.DBTxConn, migration string) error {
	if _, err := db.ExecContext(ctx, migration); err != nil {
		return fmt.Errorf("postgres: failed to run migration: %w", err)
	}

	return nil
}

func (p *Postgres) StartMigration(ctx context.Context, db driver.DBTxConn, version int64) error {
	query := fmt.Sprintf(`
		insert into %s (version, direction, ongoing)
		values ($1, 'UP', true)
	`, p.tablename)

	if _, err := db.ExecContext(ctx, query, version); err != nil {
		return fmt.Errorf("postgres: failed to start migration: %w", err)
	}

	return nil
}

func (p *Postgres) FinishMigration(ctx context.Context, db driver.DBTxConn, version int64) error {
	query := fmt.Sprintf(`
		update %s
		set ongoing = false, finished_at = current_timestamp
		where version = $1
	`, p.tablename)

	if _, err := db.ExecContext(ctx, query, version); err != nil {
		return fmt.Errorf("postgres: failed to finish migration: %w", err)
	}

	return nil
}

func (p *Postgres) RollbackMigration(ctx context.Context, db driver.DBTxConn, version int64) error {
	query := fmt.Sprintf(`
		update %s
		set direction = 'DOWN', ongoing = true
		where version = $1
	`, p.tablename)

	result, err := db.ExecContext(ctx, query, version)
	if err != nil {
		return fmt.Errorf("postgres: failed to start rollback: %w", err)
	}

	if rowsAffected, _ := result.RowsAffected(); rowsAffected == 0 {
		return fmt.Errorf("postgres: migration %d not found", version)
	}

	return nil
}

func (p *Postgres) RevertMigration(ctx context.Context, db driver.DBTxConn, version int64) error {
	query := fmt.Sprintf(`
		update %s
		set direction = 'UP', ongoing = false
		where version = $1
			and direction = 'DOWN'
			and ongoing = true
	`, p.tablename)

	result, err := db.ExecContext(ctx, query, version)
	if err != nil {
		return fmt.Errorf("postgres: failed to start rollback: %w", err)
	}

	if rowsAffected, _ := result.RowsAffected(); rowsAffected == 0 {
		return fmt.Errorf("postgres: migration %d not found", version)
	}

	return nil
}

func (p *Postgres) RemoveMigration(ctx context.Context, db driver.DBTxConn, version int64) error {
	query := fmt.Sprintf(`
		delete from %s
		where version = $1
	`, p.tablename)

	if _, err := db.ExecContext(ctx, query, version); err != nil {
		return fmt.Errorf("postgres: failed to remove migration: %w", err)
	}

	return nil
}

func (p *Postgres) GetMigrations(
	ctx context.Context,
	db driver.DBTxConn,
) (migrations []driver.Migration, err error) {
	query := fmt.Sprintf(`
		select version, direction, ongoing, started_at, finished_at
		from %s
		order by version desc
	`, p.tablename)

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("postgres: failed to get migrations: %w", err)
	}
	defer func() {
		err1 := rows.Close()
		err = errors.Join(err, err1)
	}()

	for rows.Next() {
		var m driver.Migration
		if err := rows.Scan(
			&m.Version,
			&m.Direction,
			&m.Ongoing,
			&m.StartedAt,
			&m.FinishedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres: failed to scan migration: %w", err)
		}

		migrations = append(migrations, m)
	}

	return migrations, nil
}

func (p *Postgres) Drop(ctx context.Context, db driver.DBTxConn) error {
	query := fmt.Sprintf(`
		drop table if exists %s
	`, p.tablename)

	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("postgres: failed to drop migration table: %w", err)
	}

	return nil
}

func quoteIdentifier(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
