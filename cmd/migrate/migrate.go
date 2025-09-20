package migrate

import (
	"fmt"
	"log"
	"user-management/internal/config"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file" // To load migrations from files
	"github.com/spf13/cobra"
)

// Migration command flags
var (
	up    bool
	down  bool
	fresh bool
)

// NewMigrateCmd creates the `migrate` command
func NewMigrateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Manage database migrations",
		Run:   runMigrate,
	}

	// Define flags for the command
	cmd.Flags().BoolVarP(&up, "up", "u", false, "Run migrations up")
	cmd.Flags().BoolVarP(&down, "down", "d", false, "Run migrations down")
	cmd.Flags().BoolVarP(&fresh, "fresh", "f", false, "Fresh migration (reset and run up)")

	return cmd
}

func runMigrate(cmd *cobra.Command, args []string) {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize migrations
	m, err := migrate.New(
		"file://migrations", // Path to migration files
		fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
			cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName),
	)
	if err != nil {
		log.Fatalf("Failed to initialize migrations: %v", err)
	}

	// Handle migration options
	if up {
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("Failed to apply migrations up: %v", err)
		}
		log.Println("Migrations applied successfully")
	}

	if down {
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("Failed to apply migrations down: %v", err)
		}
		log.Println("Migrations rolled back successfully")
	}

	if fresh {
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("Failed to apply migrations down (fresh): %v", err)
		}
		log.Println("Rolled back all migrations")

		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("Failed to apply migrations up (fresh): %v", err)
		}
		log.Println("Migrations applied successfully (fresh)")
	}
}
