package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"spreadsheet/api/internal/config"
	"spreadsheet/api/internal/middleware"
	internaljwt "spreadsheet/api/internal/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func testJWTConfig() *config.Config {
	return &config.Config{
		JWTSecret:     "middleware-test-secret",
		JWTAccessTTL:  10 * time.Minute,
		JWTRefreshTTL: 24 * time.Hour,
	}
}

func TestAuthMiddlewareRejectsMissingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := testJWTConfig()

	r := gin.New()
	r.GET("/protected", middleware.AuthMiddleware(cfg), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestAuthMiddlewareAcceptsAccessToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := testJWTConfig()

	token, err := internaljwt.GenerateAccessToken("user-123", cfg)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	r := gin.New()
	r.GET("/protected", middleware.AuthMiddleware(cfg), func(c *gin.Context) {
		if got := middleware.GetUserID(c); got != "user-123" {
			t.Fatalf("GetUserID() = %q, want %q", got, "user-123")
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestAuthMiddlewareRejectsRefreshToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := testJWTConfig()

	token, err := internaljwt.GenerateRefreshToken("user-456", cfg)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	r := gin.New()
	r.GET("/protected", middleware.AuthMiddleware(cfg), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}
