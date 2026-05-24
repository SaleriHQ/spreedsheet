package handler

import (
	"net/mail"
	"strings"

	"spreadsheet/api/internal/config"
	"spreadsheet/api/internal/db"
	"spreadsheet/api/internal/model"
	"spreadsheet/api/internal/pkg/code"
	"spreadsheet/api/internal/pkg/jwt"
	"spreadsheet/api/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	cfg *config.Config
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "invalid params")
		return
	}

	if _, err := mail.ParseAddress(req.Email); err != nil {
		response.Error(c, 400, code.CodeEmailFormatError, "invalid email format")
		return
	}

	if len(req.Password) < 6 {
		response.Error(c, 400, code.CodePasswordFormatErr, "password must be at least 6 characters")
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		response.Error(c, 400, code.CodeParamError, "name cannot be empty")
		return
	}
	if len(req.Name) > 50 {
		response.Error(c, 400, code.CodeParamError, "name cannot exceed 50 characters")
		return
	}

	email := strings.ToLower(req.Email)

	var existing model.User
	if err := db.GetDB().Where("email = ?", email).First(&existing).Error; err == nil {
		response.Error(c, 400, code.CodeEmailExists, "email already exists")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	user := model.User{
		Email:    email,
		Password: string(hashedPassword),
		Name:     strings.TrimSpace(req.Name),
		Avatar:   "/uploads/avatars/default.png",
	}

	if err := db.GetDB().Create(&user).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	accessToken, err := jwt.GenerateAccessToken(user.ID, h.cfg)
	if err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	refreshToken, err := jwt.GenerateRefreshToken(user.ID, h.cfg)
	if err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	response.Success(c, model.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(h.cfg.JWTAccessTTL.Seconds()),
		User: model.UserResponse{
			ID:     user.ID,
			Email:  user.Email,
			Name:   user.Name,
			Avatar: user.Avatar,
		},
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "invalid params")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	var user model.User
	if err := db.GetDB().Where("email = ?", email).First(&user).Error; err != nil {
		response.Error(c, 401, code.CodeTokenInvalid, "invalid email or password")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		response.Error(c, 401, code.CodeTokenInvalid, "invalid email or password")
		return
	}

	accessToken, err := jwt.GenerateAccessToken(user.ID, h.cfg)
	if err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	refreshToken, err := jwt.GenerateRefreshToken(user.ID, h.cfg)
	if err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	response.Success(c, model.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(h.cfg.JWTAccessTTL.Seconds()),
		User: model.UserResponse{
			ID:     user.ID,
			Email:  user.Email,
			Name:   user.Name,
			Avatar: user.Avatar,
		},
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req model.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "invalid params")
		return
	}

	claims, err := jwt.ValidateToken(req.RefreshToken, h.cfg)
	if err != nil {
		response.Error(c, 401, code.CodeRefreshTokenInvalid, "invalid refresh token")
		return
	}

	if claims.Type != "refresh" {
		response.Error(c, 401, code.CodeRefreshTokenInvalid, "token type must be refresh")
		return
	}

	var user model.User
	if err := db.GetDB().Where("id = ?", claims.UserID).First(&user).Error; err != nil {
		response.Error(c, 404, code.CodeUserNotFound, "user not found")
		return
	}

	accessToken, err := jwt.GenerateAccessToken(user.ID, h.cfg)
	if err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	response.Success(c, gin.H{
		"access_token": accessToken,
		"expires_in":   int64(h.cfg.JWTAccessTTL.Seconds()),
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetString("userId")

	var user model.User
	if err := db.GetDB().Where("id = ?", userID).First(&user).Error; err != nil {
		response.Error(c, 404, code.CodeUserNotFound, "user not found")
		return
	}

	response.Success(c, model.UserResponse{
		ID:     user.ID,
		Email:  user.Email,
		Name:   user.Name,
		Avatar: user.Avatar,
	})
}
