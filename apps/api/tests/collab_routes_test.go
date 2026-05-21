package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"spreadsheet/api/internal/collab"
	"spreadsheet/api/internal/config"
	"spreadsheet/api/internal/db"
	internaljwt "spreadsheet/api/internal/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func testCollabConfig() *config.Config {
	return &config.Config{
		JWTSecret:     "collab-test-secret",
		JWTAccessTTL:  10 * time.Minute,
		JWTRefreshTTL: 24 * time.Hour,
	}
}

func setupCollabRoutes() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := collab.NewCollabHandler(testCollabConfig())
	r.GET("/api/collab/:docId", h.HandleWebSocket)
	r.GET("/collab/:docId", h.HandleWebSocket)
	return r
}

func TestCollabRoutes_Compatibility_MissingToken(t *testing.T) {
	r := setupCollabRoutes()
	paths := []string{"/api/collab/doc-1", "/collab/doc-1"}

	for _, p := range paths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("path %s status = %d, want %d", p, w.Code, http.StatusUnauthorized)
		}
	}
}

func TestCollabRoutes_Compatibility_InvalidToken(t *testing.T) {
	r := setupCollabRoutes()
	paths := []string{"/api/collab/doc-1", "/collab/doc-1"}

	for _, p := range paths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("path %s status = %d, want %d", p, w.Code, http.StatusUnauthorized)
		}
	}
}

func TestCollabRejectsNonMember_WhenDBAvailable(t *testing.T) {
	cfg := config.Load()
	if cfg.DBName == "" || cfg.DBUser == "" {
		t.Skip("database env is not configured; skip non-member integration check")
	}
	if err := db.Init(cfg); err != nil {
		t.Skipf("database is not reachable; skip non-member integration check: %v", err)
	}

	token, err := internaljwt.GenerateAccessToken("non-member-user", cfg)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := collab.NewCollabHandler(cfg)
	r.GET("/api/collab/:docId", h.HandleWebSocket)

	req := httptest.NewRequest(http.MethodGet, "/api/collab/non-member-doc", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusForbidden)
	}
}
