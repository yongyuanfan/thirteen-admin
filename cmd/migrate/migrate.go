package migrate

import (
	"fmt"

	"thirteen-admin/app/seeds"
	"thirteen-admin/app/services"
	"thirteen-admin/internal/logging"
	appRuntime "thirteen-admin/internal/runtime"
	"thirteen-admin/internal/storage"

	"github.com/spf13/cobra"
)

var configPath string

// NewCommand 显式执行数据库迁移与初始化种子。
var NewCommand = &cobra.Command{
	Use:          "migrate",
	Short:        "Run database migration and initial seed",
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return run()
	},
}

func init() {
	NewCommand.PersistentFlags().StringVarP(&configPath, "config", "c", "config/settings.yml", "Configuration file")
}

func run() error {
	if err := appRuntime.InitializeRuntime(configPath); err != nil {
		return err
	}
	defer logging.Close()

	db, err := storage.RequireDB()
	if err != nil {
		return err
	}
	if err := seeds.AutoMigrate(db); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	seeded, err := seeds.SeedIfEmpty(db)
	if err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	if err := seeds.AutoMigrate(db); err != nil {
		return fmt.Errorf("migrate after seed: %w", err)
	}
	if seeded {
		password, err := services.RotateInitialAdminPassword(db)
		if err != nil {
			return err
		}
		secretPath, err := services.PublishInitialPassword(password)
		if err != nil {
			return err
		}
		fmt.Printf("[migrate] initial admin password written to %s (change it on first login)\n", secretPath)
	} else {
		rotated, password, err := services.RotateDefaultAdminPasswordIfNeeded(db)
		if err != nil {
			return err
		}
		if rotated {
			secretPath, err := services.PublishInitialPassword(password)
			if err != nil {
				return err
			}
			fmt.Printf("[migrate] default admin password rotated, written to %s (change it on first login)\n", secretPath)
		}
	}
	fmt.Println("[migrate] done")
	return nil
}
