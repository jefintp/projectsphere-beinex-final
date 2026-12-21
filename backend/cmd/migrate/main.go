package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"projectsphere/backend/internal/config"
	"projectsphere/backend/internal/database"
)

func main() {
	if err := run(); err != nil {
		slog.Error("database migration failed", "error", err)
		os.Exit(1)
	}
}

func run() (runErr error) {
	cfg, err := config.LoadDatabaseConfig()
	if err != nil {
		return fmt.Errorf("load database configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	connectCtx, cancelConnect := context.WithTimeout(ctx, cfg.ConnectTimeout)
	db, err := database.Connect(connectCtx, cfg)
	cancelConnect()
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			runErr = errors.Join(runErr, err)
		}
	}()

	migrationCtx, cancelMigration := context.WithTimeout(ctx, cfg.MigrationTimeout)
	defer cancelMigration()
	if err := db.Migrate(migrationCtx); err != nil {
		return err
	}
	slog.Info("database schema is up to date and verified")
	return nil
}
