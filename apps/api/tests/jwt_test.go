package tests

import (
	"testing"
	"time"

	"spreadsheet/api/internal/config"
	internaljwt "spreadsheet/api/internal/pkg/jwt"
)

func testConfig() *config.Config {
	return &config.Config{
		JWTSecret:     "test-secret",
		JWTAccessTTL:  15 * time.Minute,
		JWTRefreshTTL: 24 * time.Hour,
	}
}

func TestGenerateAndValidateAccessToken(t *testing.T) {
	cfg := testConfig()

	token, err := internaljwt.GenerateAccessToken("u1", cfg)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	claims, err := internaljwt.ValidateToken(token, cfg)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	if claims.UserID != "u1" {
		t.Fatalf("claims.UserID = %q, want %q", claims.UserID, "u1")
	}
	if claims.Type != "access" {
		t.Fatalf("claims.Type = %q, want %q", claims.Type, "access")
	}
}

func TestGenerateAndValidateRefreshToken(t *testing.T) {
	cfg := testConfig()

	token, err := internaljwt.GenerateRefreshToken("u2", cfg)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	claims, err := internaljwt.ValidateToken(token, cfg)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	if claims.UserID != "u2" {
		t.Fatalf("claims.UserID = %q, want %q", claims.UserID, "u2")
	}
	if claims.Type != "refresh" {
		t.Fatalf("claims.Type = %q, want %q", claims.Type, "refresh")
	}
}
