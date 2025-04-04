package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/krhubert/goclean/tools/golangci-custom-lint/linter/norecvptr"
	"github.com/krhubert/goclean/tools/golangci-custom-lint/pkg/gomod"

	"github.com/goccy/go-yaml"
)

const DefaultConfigPath = ".golangci.custom.yml"

type LintersConfig struct {
	Enable  []string `yaml:"enable"`
	Disable []string `yaml:"disable"`

	Settings LintersSettingsConfig `yaml:"settings"`
}

type LintersSettingsConfig struct {
	NoRecvPtr norecvptr.Settings `yaml:"norecvptr"`
}

type Config struct {
	Linters LintersConfig `yaml:"linters"`
}

func New() Config {
	return Config{
		Linters: LintersConfig{
			Enable: []string{norecvptr.Name},
		},
	}
}

func Load(path string) (Config, error) {
	cfg := New()

	path, err := getConfigPahth(path)
	if err != nil {
		return Config{}, fmt.Errorf("config: get config path: %w", err)
	}

	if path == "" {
		return cfg, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("config: open config file %s: %w", path, err)
	}

	if err := yaml.NewDecoder(
		f,
		yaml.DisallowUnknownField(),
		yaml.Strict(),
	).Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("config: decode config file %s: %w", path, err)
	}

	// disable takes precedence over enable
	cfg.Linters.Enable = slices.DeleteFunc(cfg.Linters.Enable, func(linter string) bool {
		return slices.Contains(cfg.Linters.Disable, linter)
	})

	return cfg, nil
}

func getConfigPahth(path string) (string, error) {
	if path != "" {
		return path, nil
	}

	modFile, err := gomod.GoModEnv()
	if err != nil {
		return "", fmt.Errorf("failed to find go.mod file: %w", err)
	}

	if modFile == "" {
		return "", fmt.Errorf("go.mod file not found in")
	}

	root := filepath.Dir(modFile)
	path = filepath.Join(root, DefaultConfigPath)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", nil
	}

	return path, nil
}
