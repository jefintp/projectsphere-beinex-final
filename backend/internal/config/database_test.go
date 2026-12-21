package config

import (
	"net/url"
	"testing"
)

func TestDataSourceNameEscapesCredentials(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "db.example.test",
		Port:     5432,
		Name:     "project sphere",
		User:     "app user",
		Password: "p@ss/word",
		SSLMode:  "verify-full",
	}

	parsed, err := url.Parse(cfg.DataSourceName())
	if err != nil {
		t.Fatalf("parse generated data source name: %v", err)
	}
	username := parsed.User.Username()
	password, passwordOK := parsed.User.Password()
	if username != cfg.User || !passwordOK || password != cfg.Password {
		t.Fatal("data source name did not preserve escaped credentials")
	}
	if parsed.Host != "db.example.test:5432" || parsed.Path != "/project sphere" {
		t.Fatalf("unexpected database endpoint: %s%s", parsed.Host, parsed.Path)
	}
	if parsed.Query().Get("sslmode") != cfg.SSLMode {
		t.Fatalf("unexpected sslmode: %s", parsed.Query().Get("sslmode"))
	}
}

func TestLoadDatabaseConfigRejectsInvalidPort(t *testing.T) {
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_NAME", "projectsphere")
	t.Setenv("DB_USER", "projectsphere")
	t.Setenv("DB_PASSWORD", "test-only")
	t.Setenv("DB_PORT", "not-a-port")

	if _, err := LoadDatabaseConfig(); err == nil {
		t.Fatal("expected invalid DB_PORT to be rejected")
	}
}

func TestLoadDatabaseConfigRequiresPassword(t *testing.T) {
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_NAME", "projectsphere")
	t.Setenv("DB_USER", "projectsphere")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_PORT", "5432")

	if _, err := LoadDatabaseConfig(); err == nil {
		t.Fatal("expected missing DB_PASSWORD to be rejected")
	}
}
