package main

import (
	"log"
	"net/http"
	"os"
	"user-management/cmd/migrate"
	"user-management/internal/config"
	"user-management/internal/routes"
	"user-management/pkg/database"
	"user-management/pkg/logger"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/spf13/cobra"
)

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Set up CLI root command
	rootCmd := &cobra.Command{
		Use:   "app",
		Short: "User Management Application",
		Run:   runServer, // default to running the HTTP server
	}

	// Register subcommands
	rootCmd.AddCommand(migrate.NewMigrateCmd())

	// Execute CLI
	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Command execution failed: %v", err)
	}
}

func runServer(cmd *cobra.Command, args []string) {
	// Initialize logger
	logger := logger.NewLogger()
	logger.Info("Starting application...")

	// Load config
	cfg := config.LoadConfig()

	// Connect to DB using GORM
	db, err := database.InitGorm(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database:", err)
		os.Exit(1)
	}

	// Set up router
	router := routes.SetupRoutes(db, cfg)

	// Start server
	addr := cfg.Server.Host + ":" + cfg.Server.Port
	logger.Info("Server starting on " + addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		logger.Fatal("Failed to start server:", err)
		os.Exit(1)
	}
}
