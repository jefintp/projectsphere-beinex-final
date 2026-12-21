package token

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestIssueAndParseRejectsTamperedOrExpiredTokens(t *testing.T) {
	manager, err := NewManager([]byte("0123456789abcdef0123456789abcdef"), "projectsphere-test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	userID := uuid.New()
	tenantID := uuid.New()
	now := time.Now().UTC()

	signed, sessionID, _, err := manager.Issue(userID, "TEAM_MEMBER", &tenantID, now)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := manager.Parse(signed)
	if err != nil {
		t.Fatalf("Parse() rejected a valid token: %v", err)
	}
	if claims.Subject != userID.String() || claims.ID != sessionID.String() || claims.TenantID == nil ||
		*claims.TenantID != tenantID {
		t.Fatalf("parsed claims do not match issued identity: %+v", claims)
	}

	signatureStart := strings.LastIndex(signed, ".") + 1
	replacement := byte('x')
	if signed[signatureStart] == replacement {
		replacement = 'y'
	}
	tampered := signed[:signatureStart] + string(replacement) + signed[signatureStart+1:]
	if _, err := manager.Parse(tampered); err == nil {
		t.Fatal("Parse() accepted a token with a modified signature")
	}

	expiredClaims := Claims{
		Role: "TEAM_MEMBER",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "projectsphere-test",
			Subject:   userID.String(),
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			NotBefore: jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-time.Hour)),
		},
	}
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString(manager.secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Parse(expired); err == nil {
		t.Fatal("Parse() accepted an expired token")
	}
}
