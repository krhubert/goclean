package cmd

import (
	"fmt"
	"os"

	"github.com/krhubert/goclean/tools/migrate"
	"github.com/krhubert/goclean/tools/migrate/config"

	"github.com/spf13/cobra"
)

func init() {
	cobra.EnableCommandSorting = false
}

func New() *cobra.Command {
	var configFile string
	cfg := config.New()
	cmd := &cobra.Command{
		Use:          "migrate",
		Short:        "manage database migrations",
		SilenceUsage: true,
		Args:         cobra.MinimumNArgs(1),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			configSet := cmd.Flags().Changed("config")
			// if there's no default config file and it is not set deliberately then
			// do not return an error
			if _, err := os.Stat(configFile); !configSet && os.IsNotExist(err) {
				return nil
			} else if err == nil {
				if err := config.FromYaml(configFile, cfg); err != nil {
					return err
				}
			}

			return nil
		},
	}
	cmd.CompletionOptions.DisableDefaultCmd = true
	cmd.PersistentFlags().StringVar(&configFile, "config", "goclean.migrate.yaml", "config file")
	cmd.AddGroup(&cobra.Group{ID: "migrate", Title: "migrate"})
	cmd.AddCommand(
		create(cfg),
		up(cfg),
		down(cfg),
	)
	return cmd
}

func setMigrationsFlags(cfg *config.Config, cmd *cobra.Command) {
	cmd.Flags().AddGoFlag(cfg.Dialect.AsFlag())
	cmd.Flags().StringVar(&cfg.DSN, "dsn", cfg.DSN, "dsn")
	cmd.Flags().StringVar(&cfg.Schema, "schema", cfg.Schema, "schema")
	cmd.Flags().StringVar(&cfg.Table, "table", cfg.Table, "table")
	cmd.Flags().BoolVar(&cfg.ApplyOutOfOrder, "apply-out-of-order", cfg.ApplyOutOfOrder, "apply migrations out of order")
	cmd.Flags().DurationVar(&cfg.MigrationTimeout, "migration-timeout", cfg.MigrationTimeout, "migration timeout")
	cmd.Flags().BoolVar(&cfg.Lock, "lock", cfg.Lock, "lock")
	cmd.Flags().Int64Var(&cfg.LockId, "lock-id", cfg.LockId, "lock id")
	cmd.Flags().DurationVar(&cfg.LockTimeout, "lock-timeout", cfg.LockTimeout, "lock timeout")
	cmd.Flags().StringVar(&cfg.LockSchema, "lock-schema", cfg.LockSchema, "lock schema")
	cmd.Flags().StringVar(&cfg.Dir, "dir", cfg.Dir, "dir")
}

func create(cfg *config.Config) *cobra.Command {
	var seq bool
	cmd := &cobra.Command{
		Use:     "create",
		Short:   "create new migration files",
		Args:    cobra.ExactArgs(1),
		GroupID: "migrate",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := cfg.Validate(); err != nil {
				return err
			}

			if cfg.Dir == "" {
				return fmt.Errorf("dir is required")
			}

			fup, fdown, err := migrate.CreateMigration(
				os.DirFS(cfg.Dir),
				cfg.Dir,
				seq,
				args[0],
			)
			if err != nil {
				return err
			}

			fmt.Printf("migration files created:\n %s\n %s\n", fup, fdown)
			return nil
		},
	}

	cmd.Flags().StringVar(&cfg.Dir, "dir", cfg.Dir, "dir")
	cmd.Flags().BoolVar(&seq, "seq", true, "sequential versioning")
	return cmd
}

func up(cfg *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "up",
		Short:   "apply migrations up latest version",
		Args:    cobra.MaximumNArgs(1),
		GroupID: "migrate",
		RunE: func(cmd *cobra.Command, args []string) error {
			var version migrate.Version = migrate.Latest
			if len(args) > 0 {
				if err := version.UnmarshalText([]byte(args[0])); err != nil {
					return err
				}
			}
			if err := cfg.Validate(); err != nil {
				return err
			}

			m, err := migrate.Open(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			if err := m.Up(
				cmd.Context(),
				os.DirFS(cfg.Dir),
				int64(version),
			); err != nil {
				return err
			}
			return nil
		},
	}

	setMigrationsFlags(cfg, cmd)
	return cmd
}

func down(cfg *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "down",
		Short:   "rollback migrations down to version",
		Args:    cobra.ExactArgs(1),
		GroupID: "migrate",
		RunE: func(cmd *cobra.Command, args []string) error {
			var version migrate.Version
			if err := version.UnmarshalText([]byte(args[0])); err != nil {
				return err
			}
			if err := cfg.Validate(); err != nil {
				return err
			}

			m, err := migrate.Open(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			if err := m.Down(
				cmd.Context(),
				os.DirFS(cfg.Dir),
				int64(version),
			); err != nil {
				return err
			}
			return nil
		},
	}
	setMigrationsFlags(cfg, cmd)
	return cmd
}
