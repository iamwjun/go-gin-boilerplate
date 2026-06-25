package auth

import (
	"strings"
	"testing"
	"time"
)

func TestGenerateAndParseToken(t *testing.T) {
	SetSecret("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { SetSecret("") })

	token, expiresAt, err := GenerateToken(12, 3, time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	if token == "" || expiresAt.IsZero() {
		t.Fatal("GenerateToken() returned empty token or expiration")
	}
	if strings.Contains(token, "user_id") || strings.Contains(token, "token_version") {
		t.Fatal("token should not expose claims as plaintext")
	}

	claims, err := ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
	if claims.UserID != 12 || claims.TokenVersion != 3 {
		t.Fatalf("claims = %+v, want user_id=12 token_version=3", claims)
	}
}

func TestParseTokenRejectsTampering(t *testing.T) {
	SetSecret("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { SetSecret("") })

	token, _, err := GenerateToken(12, 3, time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	parts := strings.Split(token, ".")
	replacement := "x"
	if strings.HasPrefix(parts[3], "x") {
		replacement = "y"
	}
	parts[3] = replacement + parts[3][1:]
	tampered := strings.Join(parts, ".")

	if _, err := ParseToken(tampered); err == nil {
		t.Fatal("ParseToken() should reject tampered token")
	}
}

func TestParseTokenRejectsExpiredToken(t *testing.T) {
	SetSecret("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { SetSecret("") })

	token, _, err := GenerateToken(12, 3, -time.Second)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	if _, err := ParseToken(token); err != ErrTokenExpired {
		t.Fatalf("ParseToken() error = %v, want ErrTokenExpired", err)
	}
}

func TestValidateSecretRequiresStrongSecret(t *testing.T) {
	SetSecret("short")
	t.Cleanup(func() { SetSecret("") })

	if err := ValidateSecret(); err != ErrMissingSecret {
		t.Fatalf("ValidateSecret() error = %v, want ErrMissingSecret", err)
	}
}
