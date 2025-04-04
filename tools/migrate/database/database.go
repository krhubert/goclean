package database

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// DB handles the database connection and query execution.
type DB struct {
	db *sql.DB
	*sql.Conn
}

// New creates a new database connection and returns a DB object.
// The caller is responsible for closing the sql.DB.
func New(ctx context.Context, db *sql.DB) (*DB, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("database: failed to get connection: %w", err)
	}

	return &DB{Conn: conn}, nil
}

// Open opens a new database connection and returns a DB object.
func Open(ctx context.Context, dsn string) (*DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("database: failed to open connection: %w", err)
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("database: failed to get connection: %w", err)
	}

	return &DB{db: db, Conn: conn}, nil
}

// Close closes the database connection and db if applicable.
func (db *DB) Close() error {
	if err := db.Conn.Close(); err != nil {
		return fmt.Errorf("database: failed to close connection: %w", err)
	}

	if db.db != nil {
		if err := db.db.Close(); err != nil {
			return fmt.Errorf("database: failed to close database: %w", err)
		}
	}

	return nil
}
