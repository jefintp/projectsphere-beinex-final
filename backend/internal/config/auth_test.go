package config

import (
	"testing"
	"time"
)

func TestLoadAuthConfigRequiresStrongSecretAndParsesTTL(t *testing.T) {
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("JWT_ISSUER", "projectsphere-test")
	t.Setenv("JWT_TTL", "30m")

	config, err := LoadAuthConfig()
	if err != nil {
		t.Fatalf("LoadAuthConfig() error = %v", err)
	}
	if config.JWTIssuer != "projectsphere-test" || config.JWTTTL != 30*time.Minute ||
		string(config.JWTSecret) != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("unexpected JWT config: issuer=%q ttl=%s", config.JWTIssuer, config.JWTTTL)
	}

	t.Setenv("JWT_SECRET", "too-short")
	if _, err := LoadAuthConfig(); err == nil {
		t.Fatal("LoadAuthConfig() accepted a short JWT secret")
	}
}
