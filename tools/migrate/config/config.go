package config

import (
	"bytes"
	"context"
	"fmt"
	"hash/crc32"
	"os"
	"time"

	"github.com/krhubert/goclean/tools/migrate/database/dialect"

	"github.com/goccy/go-yaml"
	"github.com/jackc/pgx/v5"
	"github.com/sethvargo/go-envconfig"
)

// Default config values
const (
	DefaultDialect          = dialect.Postgres
	DefaultDSN              = "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
	DefaultSchema           = "public"
	DefaultTable            = "schema_migrations"
	DefaultLockSchema       = "public"
	DefaultMigrationTimeout = 10 * time.Minute
	DefaultLockTimeout      = 10 * time.Minute
	DefaultDir              = "migrations"
)

var defaultLockId = genLockId("postgres", "public", "schema_migrations")

type Config struct {
	// Database dialect
	// default: postgres
	Dialect dialect.Dialect `yaml:"dialect" env:"DIALECT"`

	// Database connection string
	// default: postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable
	DSN string `yaml:"dsn" env:"DSN"`

	// Database schema
	// default: public
	Schema string `yaml:"schema" env:"SCHEMA"`

	// Migration table
	// default: schema_migrations
	Table string `yaml:"table" env:"TABLE"`

	// ApplyOutOfOrder allows to apply migrations out of order
	// default: false
	ApplyOutOfOrder bool `yaml:"apply_out_of_order" env:"APPLY_OUT_OF_ORDER"`

	// MigrationTimeout is the maximum time to wait for a single migration to complete.
	// If set to 0, no timeout will be used. This can be overridden on a per migration.
	// default: 10m
	MigrationTimeout time.Duration `yaml:"migration_timeout" env:"MIGRATION_TIMEOUT"`

	// Lock enables locking of the migration table
	// default: true
	Lock bool `yaml:"lock" env:"LOCK"`

	// LockId is the id of the lock
	// default: crc64.Checksum(databaseName:schema.table, crc64.ECMA)
	LockId int64 `yaml:"lock_id" env:"LOCK_ID"`

	// LockTimeout is the maximum time to wait for acquire the lock.
	// If set to 0, no timeout will be used.
	// default: 10m
	LockTimeout time.Duration `yaml:"lock_timeout" env:"LOCK_TIMEOUT"`

	// LockSchema is the schema to use for locking.
	// This is only applicable for cockroachdb.
	// default: public
	LockSchema string `yaml:"lock_schema" env:"LOCK_SCHEMA"`

	// Dir is the directory where the migration files are located
	// default: migrations
	Dir string `yaml:"dir" env:"DIR"`
}

// New returns a default configuration.
func New() *Config {
	return &Config{
		Dialect:          DefaultDialect,
		DSN:              DefaultDSN,
		Schema:           DefaultSchema,
		Table:            DefaultTable,
		ApplyOutOfOrder:  false,
		MigrationTimeout: DefaultMigrationTimeout,
		Lock:             true,
		LockTimeout:      DefaultLockTimeout,
		LockId:           defaultLockId,
		LockSchema:       DefaultLockSchema,
		Dir:              DefaultDir,
	}
}

func FromEnv(ctx context.Context, cfg *Config) error {
	if err := envconfig.ProcessWith(ctx, &envconfig.Config{
		Target:   cfg,
		Lookuper: envconfig.PrefixLookuper("MIGRATE_", envconfig.OsLookuper()),
	}); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	return cfg.Validate()
}

func FromYaml(file string, cfg *Config) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	if err := yaml.NewDecoder(
		bytes.NewReader(b),
		yaml.Strict(),
	).Decode(cfg); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	return cfg.Validate()
}

func (cfg *Config) Validate() error {
	if cfg.Schema == "" {
		return fmt.Errorf("migrate: schema is required")
	}

	if cfg.Table == "" {
		return fmt.Errorf("migrate: table is required")
	}

	if cfg.MigrationTimeout < 0 {
		return fmt.Errorf("migrate: migration timeout must be positive")
	}

	if cfg.LockId == 0 {
		return fmt.Errorf("migrate: lock id must be positive")
	}

	if cfg.LockTimeout < 0 {
		return fmt.Errorf("migrate: lock timeout must be positive")
	}

	if cfg.Dir == "" {
		return fmt.Errorf("migrate: dir is required")
	}

	if cfg.DSN == "" {
		return fmt.Errorf("migrate: dsn is required")
	}

	if connConfig, err := pgx.ParseConfig(cfg.DSN); err != nil {
		return fmt.Errorf("migrate: dsn %w", err)
	} else {
		// there's no straightforward yaml API to check if the lock id field was set
		// so let's check if it equals the default value and generate a new one if not
		if cfg.LockId != defaultLockId {
			cfg.LockId = genLockId(connConfig.Database, cfg.Schema, cfg.Table)
		}
	}

	return nil
}

func genLockId(database, schema, table string) int64 {
	return int64(crc32.ChecksumIEEE([]byte(database + ":" + schema + "." + table)))
}
