package migrate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/krhubert/goclean/tools/migrate/strcase"
)

func CreateMigration(
	migFS fs.FS,
	outDir string,
	sequentialVersioning bool,
	name string,
) (string, string, error) {
	// sanitize migration name
	mname := sanitizeMigrationName(name)
	if mname == "" {
		return "", "", fmt.Errorf("invalid migration name %q", name)
	}

	// check if directory exists
	if _, err := os.Stat(outDir); os.IsNotExist(err) {
		return "", "", fmt.Errorf("directory %s does not exist", outDir)
	}

	// use unix timestamp as version
	version := strconv.FormatInt(time.Now().UTC().Unix(), 10)

	// if sequential versioning is enabled, get the latest version from
	// migration files in the directory, and increment it by 1.
	if sequentialVersioning {
		migrations, err := ReadSqlMigrations(migFS)
		if err != nil {
			return "", "", fmt.Errorf("failed to create migration: %s", err)
		}

		if len(migrations) > 0 {
			version = fmt.Sprintf("%04d", migrations[len(migrations)-1].Version+1)
		} else {
			version = "0001"
		}
	}

	// first check if migration up and down files already exist in the directory
	// and if they do, return an error.
	filenameUp := fmt.Sprintf("%s_%s.up.sql", version, mname)
	filenameUp = filepath.Join(outDir, filenameUp)
	if _, err := os.Stat(filenameUp); !os.IsNotExist(err) {
		return "", "", fmt.Errorf("migration file %s already exists", filenameUp)
	}

	filenameDown := fmt.Sprintf("%s_%s.down.sql", version, mname)
	filenameDown = filepath.Join(outDir, filenameDown)
	if _, err := os.Stat(filenameDown); !os.IsNotExist(err) {
		return "", "", fmt.Errorf("migration file %s already exists", filenameDown)
	}

	// create migration up and down files
	content := []byte("-- migrate up\nselect 'up sql query';")
	if err := os.WriteFile(filenameUp, content, 0o644); err != nil {
		return "", "", fmt.Errorf("failed to create migration file %s: %s", filenameUp, err)
	}

	content = []byte("-- migrate down\nselect 'down sql query';")
	if err := os.WriteFile(filenameDown, content, 0o644); err != nil {
		return "", "", fmt.Errorf("failed to create migration file %s: %s", filenameDown, err)
	}

	return filenameUp, filenameDown, nil
}

func sanitizeMigrationName(name string) string {
	name = filepath.Base(name)
	ext := filepath.Ext(name)
	name = strings.TrimSuffix(name, ext)

	// keep only a-z, A-Z, 0-9, and _, -
	name = strings.Map(func(r rune) rune {
		if r == '_' || r == '-' ||
			(r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			unicode.IsSpace(r) {
			return r
		}
		return -1
	}, name)

	return strcase.Snake(name)
}
