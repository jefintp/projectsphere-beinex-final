package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

type AuthConfig struct {
	JWTSecret []byte
	JWTIssuer string
	JWTTTL    time.Duration
}

func LoadAuthConfig() (AuthConfig, error) {
	if err := loadDotEnv(); err != nil {
		return AuthConfig{}, err
	}

	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return AuthConfig{}, errors.New("JWT_SECRET must contain at least 32 bytes")
	}
	issuer := strings.TrimSpace(env("JWT_ISSUER", "projectsphere"))
	if issuer == "" {
		return AuthConfig{}, errors.New("JWT_ISSUER must not be empty")
	}
	ttl, err := envDuration("JWT_TTL", 15*time.Minute)
	if err != nil || ttl <= 0 || ttl > 24*time.Hour {
		return AuthConfig{}, errors.New("JWT_TTL must be a positive duration no longer than 24h")
	}

	return AuthConfig{
		JWTSecret: []byte(secret),
		JWTIssuer: issuer,
		JWTTTL:    ttl,
	}, nil
}
