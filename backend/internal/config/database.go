package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type DatabaseConfig struct {
	Host               string
	Port               int
	Name               string
	User               string
	Password           string
	SSLMode            string
	MaxOpenConnections int
	MaxIdleConnections int
	ConnectionLifetime time.Duration
	ConnectTimeout     time.Duration
	MigrationTimeout   time.Duration
}

func LoadDatabaseConfig() (DatabaseConfig, error) {
	if err := loadDotEnv(); err != nil {
		return DatabaseConfig{}, err
	}

	port, err := envInt("DB_PORT", 5432)
	if err != nil || port < 1 || port > 65535 {
		return DatabaseConfig{}, errors.New("DB_PORT must be an integer between 1 and 65535")
	}
	maxOpen, err := envInt("DB_MAX_OPEN_CONNS", 25)
	if err != nil || maxOpen < 1 {
		return DatabaseConfig{}, errors.New("DB_MAX_OPEN_CONNS must be a positive integer")
	}
	maxIdle, err := envInt("DB_MAX_IDLE_CONNS", 5)
	if err != nil || maxIdle < 0 || maxIdle > maxOpen {
		return DatabaseConfig{}, errors.New("DB_MAX_IDLE_CONNS must be between 0 and DB_MAX_OPEN_CONNS")
	}

	connectionLifetime, err := envDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute)
	if err != nil || connectionLifetime <= 0 {
		return DatabaseConfig{}, errors.New("DB_CONN_MAX_LIFETIME must be a positive duration")
	}
	connectTimeout, err := envDuration("DB_CONNECT_TIMEOUT", 5*time.Second)
	if err != nil || connectTimeout <= 0 {
		return DatabaseConfig{}, errors.New("DB_CONNECT_TIMEOUT must be a positive duration")
	}
	migrationTimeout, err := envDuration("DB_MIGRATION_TIMEOUT", 2*time.Minute)
	if err != nil || migrationTimeout <= 0 {
		return DatabaseConfig{}, errors.New("DB_MIGRATION_TIMEOUT must be a positive duration")
	}

	cfg := DatabaseConfig{
		Host:               strings.TrimSpace(env("DB_HOST", "localhost")),
		Port:               port,
		Name:               strings.TrimSpace(os.Getenv("DB_NAME")),
		User:               strings.TrimSpace(os.Getenv("DB_USER")),
		Password:           os.Getenv("DB_PASSWORD"),
		SSLMode:            strings.ToLower(strings.TrimSpace(env("DB_SSLMODE", "disable"))),
		MaxOpenConnections: maxOpen,
		MaxIdleConnections: maxIdle,
		ConnectionLifetime: connectionLifetime,
		ConnectTimeout:     connectTimeout,
		MigrationTimeout:   migrationTimeout,
	}
	if cfg.Host == "" || cfg.Name == "" || cfg.User == "" || cfg.Password == "" {
		return DatabaseConfig{}, errors.New("DB_HOST, DB_NAME, DB_USER, and DB_PASSWORD must be configured")
	}
	switch cfg.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		return DatabaseConfig{}, errors.New("DB_SSLMODE is not a supported PostgreSQL SSL mode")
	}

	return cfg, nil
}

func (c DatabaseConfig) DataSourceName() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
		Path:   c.Name,
	}
	query := u.Query()
	query.Set("sslmode", c.SSLMode)
	u.RawQuery = query.Encode()
	return u.String()
}

func loadDotEnv() error {
	err := godotenv.Load(".env")
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			return fmt.Errorf("load .env: %w", err)
		}
		return nil
	}

	if err := godotenv.Load(".." + string(os.PathSeparator) + ".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load parent .env: %w", err)
	}
	return nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return parsed, nil
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", key, err)
	}
	return parsed, nil
}
