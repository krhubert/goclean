package migrate

import (
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/krhubert/goclean/tools/migrate/database/driver"
)

type SqlMigration struct {
	Filename string
	Name     string
	Version  int64

	Up   string
	Down string

	Timeout time.Duration
}

// regexps
var (
	// {version}_{name}.(up|down).sql
	migrationFileRegex = regexp.MustCompile(`^(\d+)_(.+)\.(up|down)\.sql$`)
	timeoutRegex       = regexp.MustCompile(`--\s+migrate:timeout [0-9smh]+`)
)

func ReadSqlMigrations(fsys fs.FS) ([]*SqlMigration, error) {
	files, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations: %w", err)
	}

	m := make(map[int64]*SqlMigration)

	for _, file := range files {
		if !migrationFileRegex.MatchString(file) {
			return nil, fmt.Errorf("invalid migration file name: %s", file)
		}

		f, err := fsys.Open(file)
		if err != nil {
			return nil, fmt.Errorf("failed to open migration file: %w", err)
		}
		query, err := io.ReadAll(f)
		if err != nil {
			return nil, fmt.Errorf("failed to read migration file: %w", err)
		}
		if err := f.Close(); err != nil {
			return nil, fmt.Errorf("failed to close migration file: %w", err)
		}

		// skip file extension
		file = strings.TrimSuffix(file, ".sql")

		// get direction
		var direction string
		if strings.HasSuffix(file, ".up") {
			file = strings.TrimSuffix(file, ".up")
			direction = "up"
		} else if strings.HasSuffix(file, ".down") {
			file = strings.TrimSuffix(file, ".down")
			direction = "down"
		}

		// get version and name
		version, name, _ := strings.Cut(file, "_")
		v, _ := strconv.ParseInt(version, 10, 64)

		// parse timeout
		var timeout time.Duration
		if t := timeoutRegex.FindString(string(query)); t != "" {
			timeout, err = time.ParseDuration(t)
			if err != nil {
				return nil, fmt.Errorf("failed to parse timeout: %w", err)
			}
		}

		if _, ok := m[v]; !ok {
			m[v] = &SqlMigration{
				Filename: file,
				Name:     name,
				Version:  v,
				Timeout:  timeout,
			}
		}

		switch direction {
		case "up":
			if m[v].Up != "" {
				return nil, fmt.Errorf("duplicate up migration for version %d", v)
			}
			m[v].Up = string(query)
		case "down":
			if m[v].Down != "" {
				return nil, fmt.Errorf("duplicate down migration for version %d", v)
			}
			m[v].Down = string(query)
		}
	}

	for _, m := range m {
		if m.Up == "" {
			return nil, fmt.Errorf("missing up migration for version %d", m.Version)
		}
		if m.Down == "" {
			return nil, fmt.Errorf("missing down migration for version %d", m.Version)
		}
	}

	migrations := make([]*SqlMigration, 0, len(m))
	for _, m := range m {
		migrations = append(migrations, m)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

func findUpCandidates(
	sqlMigrations []*SqlMigration,
	dbMigrations []driver.Migration,
	version int64,
	allowOutOfOrder bool,
) ([]*SqlMigration, error) {
	dbVersions, maxDbVersion := getDbVersions(dbMigrations)

	missing := make([]*SqlMigration, 0)
	for _, m := range sqlMigrations {
		if dbVersions[m.Version] {
			continue
		}

		if m.Version < maxDbVersion && m.Version <= version {
			if !allowOutOfOrder {
				return nil, fmt.Errorf("migration %s out of order", m.Filename)
			}
			missing = append(missing, m)
		}

		if m.Version > maxDbVersion && m.Version <= version {
			missing = append(missing, m)
		}
	}

	return missing, nil
}

func findDownCandidates(
	sqlMigrations []*SqlMigration,
	dbMigrations []driver.Migration,
	version int64,
) []*SqlMigration {
	dbVersions, _ := getDbVersions(dbMigrations)

	missing := make([]*SqlMigration, 0)
	for _, m := range sqlMigrations {
		if !dbVersions[m.Version] {
			continue
		}

		if m.Version >= version {
			missing = append(missing, m)
		}
	}

	return missing
}

func getDbVersions(dbMigrations []driver.Migration) (map[int64]bool, int64) {
	versions := make(map[int64]bool)
	maxVersion := int64(-1)
	for _, m := range dbMigrations {
		if m.Ongoing {
			continue
		}
		versions[m.Version] = true
		maxVersion = max(maxVersion, m.Version)
	}
	return versions, maxVersion
}
