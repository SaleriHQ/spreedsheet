package model

type RegisterRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	Name     string `json:"name" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type UserResponse struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}

type AuthResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresIn    int64        `json:"expires_in"`
	User         UserResponse `json:"user"`
}

type CreateDocRequest struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

type UpdateDocRequest struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

type CreateTableRequest struct {
	Name string `json:"name"`
}

type UpdateTableRequest struct {
	Name        string      `json:"name"`
	Columns     []Column    `json:"columns"`
	FrozenRows  int         `json:"frozenRows"`
	FrozenCols  int         `json:"frozenCols"`
	Action      string      `json:"action"`
	Column      *Column     `json:"column"`
	ColumnID    string      `json:"columnId"`
	Width       int         `json:"width"`
}

type CreateRowRequest struct {
	Data map[string]interface{} `json:"data" binding:"required"`
}

type UpdateRowRequest struct {
	Data map[string]interface{} `json:"data" binding:"required"`
}

type BatchRowsRequest struct {
	Rows []CreateRowRequest `json:"rows" binding:"required"`
}

type BatchUpdateRowsRequest struct {
	RowIDs []string                 `json:"rowIds" binding:"required"`
	Data   map[string]interface{}   `json:"data" binding:"required"`
}

type BatchDeleteRowsRequest struct {
	RowIDs []string `json:"rowIds" binding:"required"`
}

type ListDocsResponse struct {
	Items   []Document   `json:"items"`
	Total   int64        `json:"total"`
	Page    int          `json:"page"`
	PageSize int         `json:"pageSize"`
}

type DocumentWithTables struct {
	Document Document `json:"document"`
	Tables   []Table  `json:"tables"`
}

type ListRowsResponse struct {
	Rows     []Row                  `json:"rows"`
	Total    int64                   `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"pageSize"`
	Grouped  map[string][]Row        `json:"grouped"`
}

type BatchCreateResponse struct {
	Rows []Row `json:"rows"`
}

type BatchUpdateResponse struct {
	Updated int `json:"updated"`
}

type BatchDeleteResponse struct {
	Deleted int `json:"deleted"`
}

type UploadResponse struct {
	FileID   string `json:"fileId"`
	Filename string `json:"filename"`
	URL      string `json:"url"`
	Size     int64  `json:"size"`
	MimeType string `json:"mimeType"`
}

type SearchUsersRequest struct {
	Q      string `form:"q" binding:"required"`
	Limit  int    `form:"limit"`
}