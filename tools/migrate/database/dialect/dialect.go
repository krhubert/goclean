package dialect

import (
	"flag"
	"fmt"
)

// Dialect is the type of database dialect.
type Dialect string

const (
	Postgres Dialect = "postgres"
)

// UnmarshalText implements the encoding.TextUnmarshaler interface.
func (d *Dialect) UnmarshalText(text []byte) error {
	return d.Set(string(text))
}

// Set implements the flag.Value interface.
func (d *Dialect) Set(text string) error {
	switch text {
	case "postgres", "postgresql", "pgx":
		*d = Postgres
	default:
		return fmt.Errorf("unsupported dialect: %q", text)
	}
	return nil
}

// String implements the fmt.Stringer interface.
func (d Dialect) String() string {
	return string(d)
}

func (d *Dialect) AsFlag() *flag.Flag {
	return &flag.Flag{
		Name:     "dialect",
		Usage:    "database dialect [postgres]",
		Value:    d,
		DefValue: d.String(),
	}
}
