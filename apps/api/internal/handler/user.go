package handler

import (
	"strconv"

	"spreadsheet/api/internal/db"
	"spreadsheet/api/internal/model"
	"spreadsheet/api/internal/pkg/code"
	"spreadsheet/api/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

func SearchUsers(c *gin.Context) {
	q := c.Query("q")
	if q == "" {
		response.Error(c, 400, code.CodeParamError, "搜索关键词不能为空")
		return
	}

	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
		if limit > 50 {
			limit = 50
		}
	}

	var users []model.User
	searchPattern := "%" + q + "%"
	db.GetDB().
		Where("name ILIKE ? OR email ILIKE ?", searchPattern, searchPattern).
		Limit(limit).
		Find(&users)

	var userResponses []model.UserResponse
	for _, u := range users {
		userResponses = append(userResponses, model.UserResponse{
			ID:     u.ID,
			Email:  u.Email,
			Name:   u.Name,
			Avatar: u.Avatar,
		})
	}

	response.Success(c, userResponses)
}
