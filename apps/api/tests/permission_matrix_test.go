package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"spreadsheet/api/internal/config"
	"spreadsheet/api/internal/db"
	"spreadsheet/api/internal/handler"
	"spreadsheet/api/internal/middleware"
	"spreadsheet/api/internal/model"
	internaljwt "spreadsheet/api/internal/pkg/jwt"

	"github.com/gin-gonic/gin"
)

type apiResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func setupPermissionTest(t *testing.T) (*config.Config, *gin.Engine) {
	t.Helper()
	cfg := config.Load()
	if cfg.DBName == "" || cfg.DBUser == "" {
		t.Skip("database env is not configured; skip permission matrix tests")
	}
	if cfg.JWTSecret == "" {
		cfg.JWTSecret = "permission-matrix-test-secret"
		cfg.JWTAccessTTL = 10 * time.Minute
		cfg.JWTRefreshTTL = 24 * time.Hour
	}
	if err := db.Init(cfg); err != nil {
		t.Skipf("database is not reachable; skip permission matrix tests: %v", err)
	}
	if err := db.ResetAllData(); err != nil {
		t.Fatalf("ResetAllData() error = %v", err)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware(cfg))
	api.GET("/docs/:id", handler.GetDoc)
	api.PUT("/docs/:id/tables/:tid", handler.UpdateTable)
	api.POST("/tables/:tid/rows", handler.CreateRow)
	api.GET("/tables/:tid/columns/:cid/options", handler.GetColumnOptions)
	return cfg, r
}

func createUser(t *testing.T, email string) model.User {
	t.Helper()
	u := model.User{
		Email:    email,
		Password: "hashed-pwd",
		Name:     email,
	}
	if err := db.GetDB().Create(&u).Error; err != nil {
		t.Fatalf("create user error = %v", err)
	}
	return u
}

func createDocWithOwnerAndTable(t *testing.T, ownerID string, columns model.Columns) (model.Document, model.Table) {
	t.Helper()
	doc := model.Document{
		OwnerID: ownerID,
		Name:    "perm-doc",
		Icon:    "d",
	}
	if err := db.GetDB().Create(&doc).Error; err != nil {
		t.Fatalf("create doc error = %v", err)
	}
	member := model.DocMember{DocID: doc.ID, UserID: ownerID, Role: "owner"}
	if err := db.GetDB().Create(&member).Error; err != nil {
		t.Fatalf("create owner member error = %v", err)
	}
	table := model.Table{
		DocID:   doc.ID,
		Name:    "t1",
		Columns: columns,
	}
	if err := db.GetDB().Create(&table).Error; err != nil {
		t.Fatalf("create table error = %v", err)
	}
	return doc, table
}

func addMember(t *testing.T, docID string, userID string, role string) {
	t.Helper()
	m := model.DocMember{DocID: docID, UserID: userID, Role: role}
	if err := db.GetDB().Create(&m).Error; err != nil {
		t.Fatalf("add member error = %v", err)
	}
}

func tokenFor(t *testing.T, cfg *config.Config, userID string) string {
	t.Helper()
	token, err := internaljwt.GenerateAccessToken(userID, cfg)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}
	return token
}

func doJSONRequest(t *testing.T, r *gin.Engine, method string, path string, token string, body interface{}) (int, apiResp) {
	t.Helper()
	var reqBody []byte
	var err error
	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("json marshal error = %v", err)
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(reqBody))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var resp apiResp
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w.Code, resp
}

func TestPermissionMatrix_DocRead_ViewerAllowed_NonMemberForbidden(t *testing.T) {
	cfg, r := setupPermissionTest(t)

	owner := createUser(t, "owner_read@example.com")
	viewer := createUser(t, "viewer_read@example.com")
	outsider := createUser(t, "outsider_read@example.com")
	doc, _ := createDocWithOwnerAndTable(t, owner.ID, model.Columns{})
	addMember(t, doc.ID, viewer.ID, "viewer")

	viewerStatus, _ := doJSONRequest(
		t,
		r,
		http.MethodGet,
		"/api/docs/"+doc.ID,
		tokenFor(t, cfg, viewer.ID),
		nil,
	)
	if viewerStatus != http.StatusOK {
		t.Fatalf("viewer GET /api/docs/:id status = %d, want %d", viewerStatus, http.StatusOK)
	}

	outsiderStatus, outsiderResp := doJSONRequest(
		t,
		r,
		http.MethodGet,
		"/api/docs/"+doc.ID,
		tokenFor(t, cfg, outsider.ID),
		nil,
	)
	if outsiderStatus != http.StatusForbidden {
		t.Fatalf("non-member GET /api/docs/:id status = %d, want %d", outsiderStatus, http.StatusForbidden)
	}
	if outsiderResp.Code == 0 {
		t.Fatalf("non-member GET /api/docs/:id response code should be business error code, got 0")
	}
}

func TestPermissionMatrix_TableUpdate_ViewerForbidden_EditorAllowed(t *testing.T) {
	cfg, r := setupPermissionTest(t)

	owner := createUser(t, "owner_table@example.com")
	editor := createUser(t, "editor_table@example.com")
	viewer := createUser(t, "viewer_table@example.com")
	doc, table := createDocWithOwnerAndTable(t, owner.ID, model.Columns{})
	addMember(t, doc.ID, editor.ID, "editor")
	addMember(t, doc.ID, viewer.ID, "viewer")

	payload := map[string]interface{}{
		"name": "renamed",
	}

	editorStatus, _ := doJSONRequest(
		t,
		r,
		http.MethodPut,
		"/api/docs/"+doc.ID+"/tables/"+table.ID,
		tokenFor(t, cfg, editor.ID),
		payload,
	)
	if editorStatus != http.StatusOK {
		t.Fatalf("editor PUT /api/docs/:id/tables/:tid status = %d, want %d", editorStatus, http.StatusOK)
	}

	viewerStatus, viewerResp := doJSONRequest(
		t,
		r,
		http.MethodPut,
		"/api/docs/"+doc.ID+"/tables/"+table.ID,
		tokenFor(t, cfg, viewer.ID),
		payload,
	)
	if viewerStatus != http.StatusForbidden {
		t.Fatalf("viewer PUT /api/docs/:id/tables/:tid status = %d, want %d", viewerStatus, http.StatusForbidden)
	}
	if viewerResp.Code == 0 {
		t.Fatalf("viewer PUT /api/docs/:id/tables/:tid response code should be business error code, got 0")
	}
}

func TestPermissionMatrix_RowCreate_ViewerForbidden_EditorAllowed(t *testing.T) {
	cfg, r := setupPermissionTest(t)

	owner := createUser(t, "owner_row@example.com")
	editor := createUser(t, "editor_row@example.com")
	viewer := createUser(t, "viewer_row@example.com")
	doc, table := createDocWithOwnerAndTable(t, owner.ID, model.Columns{
		{ID: "col_text", Name: "Text", Type: "text"},
	})
	addMember(t, doc.ID, editor.ID, "editor")
	addMember(t, doc.ID, viewer.ID, "viewer")

	payload := map[string]interface{}{
		"data": map[string]interface{}{
			"col_text": "hello",
		},
	}

	editorStatus, _ := doJSONRequest(
		t,
		r,
		http.MethodPost,
		"/api/tables/"+table.ID+"/rows",
		tokenFor(t, cfg, editor.ID),
		payload,
	)
	if editorStatus != http.StatusOK {
		t.Fatalf("editor POST /api/tables/:tid/rows status = %d, want %d", editorStatus, http.StatusOK)
	}

	viewerStatus, viewerResp := doJSONRequest(
		t,
		r,
		http.MethodPost,
		"/api/tables/"+table.ID+"/rows",
		tokenFor(t, cfg, viewer.ID),
		payload,
	)
	if viewerStatus != http.StatusForbidden {
		t.Fatalf("viewer POST /api/tables/:tid/rows status = %d, want %d", viewerStatus, http.StatusForbidden)
	}
	if viewerResp.Code == 0 {
		t.Fatalf("viewer POST /api/tables/:tid/rows response code should be business error code, got 0")
	}
}

func TestPermissionMatrix_ColumnOptions_ViewerAllowed_NonMemberForbidden(t *testing.T) {
	cfg, r := setupPermissionTest(t)

	owner := createUser(t, "owner_opt@example.com")
	viewer := createUser(t, "viewer_opt@example.com")
	outsider := createUser(t, "outsider_opt@example.com")
	doc, table := createDocWithOwnerAndTable(t, owner.ID, model.Columns{
		{ID: "status", Name: "Status", Type: "select", Options: []string{"todo", "done"}},
	})
	addMember(t, doc.ID, viewer.ID, "viewer")

	viewerStatus, _ := doJSONRequest(
		t,
		r,
		http.MethodGet,
		"/api/tables/"+table.ID+"/columns/status/options",
		tokenFor(t, cfg, viewer.ID),
		nil,
	)
	if viewerStatus != http.StatusOK {
		t.Fatalf("viewer GET options status = %d, want %d", viewerStatus, http.StatusOK)
	}

	outsiderStatus, outsiderResp := doJSONRequest(
		t,
		r,
		http.MethodGet,
		"/api/tables/"+table.ID+"/columns/status/options",
		tokenFor(t, cfg, outsider.ID),
		nil,
	)
	if outsiderStatus != http.StatusForbidden {
		t.Fatalf("non-member GET options status = %d, want %d", outsiderStatus, http.StatusForbidden)
	}
	if outsiderResp.Code == 0 {
		t.Fatalf("non-member GET options response code should be business error code, got 0")
	}
}
