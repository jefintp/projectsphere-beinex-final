package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"projectsphere/backend/internal/bootstrap"
	"projectsphere/backend/internal/config"
	"projectsphere/backend/internal/database"
)

func main() {
	if err := run(); err != nil {
		slog.Error("create additional Super Admin failed", "error", err)
		os.Exit(1)
	}
}

func run() (runErr error) {
	name := strings.TrimSpace(os.Getenv("NEW_SUPER_ADMIN_NAME"))
	email := strings.TrimSpace(os.Getenv("NEW_SUPER_ADMIN_EMAIL"))
	password := os.Getenv("NEW_SUPER_ADMIN_PASSWORD")
	if name == "" || email == "" || password == "" {
		return fmt.Errorf(
			"NEW_SUPER_ADMIN_NAME, NEW_SUPER_ADMIN_EMAIL, and NEW_SUPER_ADMIN_PASSWORD are required",
		)
	}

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
			runErr = errors.Join(runErr, fmt.Errorf("close database: %w", err))
		}
	}()

	if err := db.Verify(ctx); err != nil {
		return fmt.Errorf("database schema is not ready; run migrations first: %w", err)
	}
	if err := bootstrap.CreateSuperAdmin(ctx, db.Client, bootstrap.SuperAdminConfig{
		Name: name, Email: email, Password: password,
	}); err != nil {
		return err
	}
	slog.Info("created additional ProjectSphere Super Admin", "email", email)
	return nil
}
