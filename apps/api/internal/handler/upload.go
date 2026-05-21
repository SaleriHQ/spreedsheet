package handler

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"spreadsheet/api/internal/config"
	"spreadsheet/api/internal/db"
	"spreadsheet/api/internal/model"
	"spreadsheet/api/internal/pkg/code"
	"spreadsheet/api/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UploadHandler struct {
	cfg *config.Config
}

func NewUploadHandler(cfg *config.Config) *UploadHandler {
	return &UploadHandler{cfg: cfg}
}

var AllowedImageTypes = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

var AllowedDocTypes = map[string]string{
	"image/png":          ".png",
	"image/jpeg":         ".jpg",
	"image/gif":          ".gif",
	"image/webp":         ".webp",
	"application/pdf":    ".pdf",
	"application/msword": ".doc",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": ".docx",
	"application/vnd.ms-excel": ".xls",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": ".xlsx",
	"text/csv":   ".csv",
	"text/plain": ".txt",
}

func (h *UploadHandler) UploadFile(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, 400, code.CodeParamError, "file is required")
		return
	}
	defer file.Close()

	if header.Size > h.cfg.UploadMaxSizeMB*1024*1024 {
		response.Error(c, 400, code.CodeFileTooLarge, fmt.Sprintf("file size cannot exceed %dMB", h.cfg.UploadMaxSizeMB))
		return
	}

	contentType, ext, ok := DetectTypeAndExt(file, header, AllowedDocTypes)
	if !ok {
		response.Error(c, 400, code.CodeFileTypeUnsupported, "unsupported file type")
		return
	}

	now := time.Now()
	relDir := filepath.Join("files", fmt.Sprintf("%d", now.Year()), fmt.Sprintf("%02d", now.Month()))
	dir := filepath.Join(h.cfg.UploadDir, relDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	fileID := uuid.New().String()
	filename := fileID + ext
	filePath := filepath.Join(dir, filename)

	out, err := os.Create(filePath)
	if err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	publicURL := "/uploads/" + filepath.ToSlash(filepath.Join(relDir, filename))
	response.Success(c, model.UploadResponse{
		FileID:   fileID,
		Filename: header.Filename,
		URL:      publicURL,
		Size:     header.Size,
		MimeType: contentType,
	})
}

func (h *UploadHandler) UploadAvatar(c *gin.Context) {
	userID := c.GetString("userId")

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, 400, code.CodeParamError, "file is required")
		return
	}
	defer file.Close()

	if header.Size > 2*1024*1024 {
		response.Error(c, 400, code.CodeFileTooLarge, "avatar file size cannot exceed 2MB")
		return
	}

	contentType, ext, ok := DetectTypeAndExt(file, header, AllowedImageTypes)
	if !ok {
		response.Error(c, 400, code.CodeFileTypeUnsupported, "unsupported avatar type")
		return
	}

	now := time.Now()
	relDir := filepath.Join("avatars", fmt.Sprintf("%d", now.Year()), fmt.Sprintf("%02d", now.Month()))
	dir := filepath.Join(h.cfg.UploadDir, relDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	fileID := uuid.New().String()
	filename := fileID + ext
	filePath := filepath.Join(dir, filename)

	out, err := os.Create(filePath)
	if err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	avatarURL := "/uploads/" + filepath.ToSlash(filepath.Join(relDir, filename))
	db.GetDB().Model(&model.User{}).Where("id = ?", userID).Update("avatar", avatarURL)

	response.Success(c, model.UploadResponse{
		FileID:   fileID,
		Filename: header.Filename,
		URL:      avatarURL,
		Size:     header.Size,
		MimeType: contentType,
	})
}

func getFileExt(header *multipart.FileHeader) string {
	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".jpg", ".jpeg":
		return ".jpg"
	case ".png":
		return ".png"
	case ".gif":
		return ".gif"
	case ".webp":
		return ".webp"
	case ".pdf":
		return ".pdf"
	case ".doc":
		return ".doc"
	case ".docx":
		return ".docx"
	case ".xls":
		return ".xls"
	case ".xlsx":
		return ".xlsx"
	case ".csv":
		return ".csv"
	case ".txt":
		return ".txt"
	default:
		return ext
	}
}

func parseFileSize(sizeStr string) int64 {
	size, _ := strconv.ParseInt(sizeStr, 10, 64)
	return size
}

func SaveUploadFile(file multipart.File, header *multipart.FileHeader, uploadType string, cfg *config.Config) (string, error) {
	now := time.Now()

	var relDir string
	if uploadType == "avatar" {
		relDir = filepath.Join("avatars", fmt.Sprintf("%d", now.Year()), fmt.Sprintf("%02d", now.Month()))
	} else {
		relDir = filepath.Join("files", fmt.Sprintf("%d", now.Year()), fmt.Sprintf("%02d", now.Month()))
	}

	dir := filepath.Join(cfg.UploadDir, relDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	fileID := uuid.New().String()
	ext := getFileExt(header)
	filename := fileID + ext
	filePath := filepath.Join(dir, filename)

	out, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		return "", err
	}

	return "/uploads/" + filepath.ToSlash(filepath.Join(relDir, filename)), nil
}

func ValidateFileType(header *multipart.FileHeader, allowedTypes map[string]string) bool {
	contentType := header.Header.Get("Content-Type")
	if _, ok := allowedTypes[contentType]; ok {
		return true
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	for _, e := range allowedTypes {
		if e == ext {
			return true
		}
	}

	return false
}

func GetContentType(file multipart.File) string {
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	if seeker, ok := file.(io.Seeker); ok {
		_, _ = seeker.Seek(0, io.SeekStart)
	}
	if n <= 0 {
		return "application/octet-stream"
	}
	return http.DetectContentType(buf[:n])
}

func DetectTypeAndExt(file multipart.File, header *multipart.FileHeader, allowedTypes map[string]string) (string, string, bool) {
	contentType := GetContentType(file)
	if ext, ok := allowedTypes[contentType]; ok {
		return contentType, ext, true
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	for allowedType, allowedExt := range allowedTypes {
		if allowedExt == ext {
			return allowedType, allowedExt, true
		}
	}

	return "", "", false
}
