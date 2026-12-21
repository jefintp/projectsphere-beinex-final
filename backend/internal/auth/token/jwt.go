package token

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	Role     string     `json:"role"`
	TenantID *uuid.UUID `json:"tenant_id,omitempty"`
	jwt.RegisteredClaims
}

type Manager struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

func NewManager(secret []byte, issuer string, ttl time.Duration) (*Manager, error) {
	if len(secret) < 32 || issuer == "" || ttl <= 0 {
		return nil, errors.New("JWT configuration is invalid")
	}
	return &Manager{secret: append([]byte(nil), secret...), issuer: issuer, ttl: ttl}, nil
}

func (m *Manager) Issue(userID uuid.UUID, role string, tenantID *uuid.UUID, now time.Time) (string, uuid.UUID, time.Time, error) {
	sessionID := uuid.New()
	expiresAt := now.Add(m.ttl)
	claims := Claims{
		Role:     role,
		TenantID: tenantID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   userID.String(),
			ID:        sessionID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", uuid.Nil, time.Time{}, err
	}
	return signed, sessionID, expiresAt, nil
}

func (m *Manager) Parse(raw string) (Claims, error) {
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(parsed *jwt.Token) (any, error) {
			if parsed.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected JWT signing method")
			}
			return m.secret, nil
		},
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil || !parsed.Valid {
		return Claims{}, errors.New("invalid or expired access token")
	}
	if _, err := uuid.Parse(claims.Subject); err != nil {
		return Claims{}, errors.New("invalid token subject")
	}
	if _, err := uuid.Parse(claims.ID); err != nil {
		return Claims{}, errors.New("invalid token identifier")
	}
	if claims.Role == "" {
		return Claims{}, errors.New("token role is missing")
	}
	return *claims, nil
}

func (m *Manager) TTL() time.Duration {
	return m.ttl
}
