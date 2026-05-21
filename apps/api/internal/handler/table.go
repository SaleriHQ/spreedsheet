package handler

import (
	"fmt"
	"strings"

	"spreadsheet/api/internal/db"
	"spreadsheet/api/internal/model"
	"spreadsheet/api/internal/pkg/code"
	"spreadsheet/api/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var validColumnTypes = map[string]bool{
	"text":        true,
	"number":      true,
	"select":      true,
	"multiSelect": true,
	"date":        true,
	"checkbox":    true,
	"user":        true,
	"phone":       true,
	"email":       true,
	"url":         true,
	"attachment":  true,
	"autoNumber":  true,
	"formula":     true,
	"lookup":      true,
}

func IsOptionColumnType(t string) bool {
	return t == "select" || t == "multiSelect"
}

func GetColumnOptions(c *gin.Context) {
	tableID := c.Param("tid")
	columnID := c.Param("cid")
	userID := c.GetString("userId")

	var table model.Table
	if err := db.GetDB().Where("id = ?", tableID).First(&table).Error; err != nil {
		response.Error(c, 404, code.CodeTableNotFound, "table not found")
		return
	}

	var doc model.Document
	if err := db.GetDB().Where("id = ?", table.DocID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "document not found")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", table.DocID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "no permission")
		return
	}

	for _, col := range table.Columns {
		if col.ID != columnID {
			continue
		}
		if !IsOptionColumnType(col.Type) {
			response.Error(c, 400, code.CodeParamError, "column is not select or multiSelect")
			return
		}
		response.Success(c, gin.H{
			"columnId": columnID,
			"options":  col.Options,
		})
		return
	}

	response.Error(c, 404, code.CodeParamError, "column not found")
}

func ListTables(c *gin.Context) {
	docID := c.Param("id")
	userID := c.GetString("userId")

	var doc model.Document
	if err := db.GetDB().Where("id = ?", docID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", docID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	var tables []model.Table
	if err := db.GetDB().Where("doc_id = ?", docID).Find(&tables).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	response.Success(c, tables)
}

func CreateTable(c *gin.Context) {
	docID := c.Param("id")
	userID := c.GetString("userId")

	var doc model.Document
	if err := db.GetDB().Where("id = ?", docID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", docID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	if member.Role == "viewer" {
		response.Error(c, 403, code.CodeNoEditPermission, "无编辑权限")
		return
	}

	var req model.CreateTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "invalid params")
		return
	}

	var tableCount int64
	if err := db.GetDB().Model(&model.Table{}).Where("doc_id = ?", docID).Count(&tableCount).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	name := req.Name
	if strings.TrimSpace(name) == "" {
		name = fmt.Sprintf("table%d", tableCount+1)
	}

	table := model.Table{
		DocID:   docID,
		Name:    name,
		Columns: model.Columns{},
	}

	tx := db.GetDB().Begin()
	if err := tx.Create(&table).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "服务器错误")
		return
	}

	if err := tx.Model(&doc).Update("updated_at", db.GetDB().NowFunc()).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "服务器错误")
		return
	}

	response.Success(c, table)
}

func UpdateTable(c *gin.Context) {
	docID := c.Param("id")
	tableID := c.Param("tid")
	userID := c.GetString("userId")

	var doc model.Document
	if err := db.GetDB().Where("id = ?", docID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", docID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	if member.Role == "viewer" {
		response.Error(c, 403, code.CodeNoEditPermission, "无编辑权限")
		return
	}

	var table model.Table
	if err := db.GetDB().Where("id = ? AND doc_id = ?", tableID, docID).First(&table).Error; err != nil {
		response.Error(c, 404, code.CodeTableNotFound, "表格不存在")
		return
	}

	var req model.UpdateTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "参数错误")
		return
	}

	if req.Action != "" {
		switch req.Action {
		case "addColumn":
			if req.Column == nil {
				response.Error(c, 400, code.CodeParamError, "缺少column参数")
				return
			}
			if strings.TrimSpace(req.Column.Name) == "" {
				response.Error(c, 400, code.CodeParamError, "列名称不能为空")
				return
			}
			if !validColumnTypes[req.Column.Type] {
				response.Error(c, 400, code.CodeTypeMismatch, "不支持的列类型")
				return
			}

			if req.Column.ID == "" {
				req.Column.ID = "col_" + uuid.New().String()[:8]
			}
			if req.Column.Width == 0 {
				req.Column.Width = 200
			}
			if req.Column.Width < 60 || req.Column.Width > 500 {
				response.Error(c, 400, code.CodeParamError, "列宽必须在60-500之间")
				return
			}

			newCols := append(table.Columns, *req.Column)
			table.Columns = newCols
			if err := db.GetDB().Model(&table).Update("columns", table.Columns).Error; err != nil {
				response.Error(c, 500, code.CodeServerError, "server error")
				return
			}

		case "updateColumn":
			if req.Column == nil || req.Column.ID == "" {
				response.Error(c, 400, code.CodeParamError, "缺少column或column.id")
				return
			}
			if strings.TrimSpace(req.Column.Name) == "" {
				response.Error(c, 400, code.CodeParamError, "列名称不能为空")
				return
			}
			if !validColumnTypes[req.Column.Type] {
				response.Error(c, 400, code.CodeTypeMismatch, "不支持的列类型")
				return
			}

			for i, col := range table.Columns {
				if col.ID == req.Column.ID {
					table.Columns[i] = *req.Column
					break
				}
			}
			if err := db.GetDB().Model(&table).Update("columns", table.Columns).Error; err != nil {
				response.Error(c, 500, code.CodeServerError, "server error")
				return
			}

		case "deleteColumn":
			if req.ColumnID == "" {
				response.Error(c, 400, code.CodeParamError, "缺少columnId")
				return
			}

			var newCols []model.Column
			for _, col := range table.Columns {
				if col.ID != req.ColumnID {
					newCols = append(newCols, col)
				}
			}
			table.Columns = newCols
			if err := db.GetDB().Model(&table).Update("columns", table.Columns).Error; err != nil {
				response.Error(c, 500, code.CodeServerError, "server error")
				return
			}

		case "updateColumnWidth":
			if req.ColumnID == "" || req.Width == 0 {
				response.Error(c, 400, code.CodeParamError, "缺少columnId或width")
				return
			}
			if req.Width < 60 || req.Width > 500 {
				response.Error(c, 400, code.CodeParamError, "列宽必须在60-500之间")
				return
			}

			for i, col := range table.Columns {
				if col.ID == req.ColumnID {
					table.Columns[i].Width = req.Width
					break
				}
			}
			if err := db.GetDB().Model(&table).Update("columns", table.Columns).Error; err != nil {
				response.Error(c, 500, code.CodeServerError, "server error")
				return
			}

		default:
			response.Error(c, 400, code.CodeParamError, "不支持的操作")
			return
		}
	} else {
		updates := make(map[string]interface{})
		if req.Name != "" {
			updates["name"] = req.Name
		}
		if req.Columns != nil {
			for _, col := range req.Columns {
				if !validColumnTypes[col.Type] {
					response.Error(c, 400, code.CodeTypeMismatch, "不支持的列类型")
					return
				}
			}
			updates["columns"] = req.Columns
		}
		if req.FrozenRows >= 0 {
			updates["frozen_rows"] = req.FrozenRows
		}
		if req.FrozenCols >= 0 {
			updates["frozen_cols"] = req.FrozenCols
		}

		if len(updates) > 0 {
			if err := db.GetDB().Model(&table).Updates(updates).Error; err != nil {
				response.Error(c, 500, code.CodeServerError, "server error")
				return
			}
		}
	}

	response.Success(c, table)
}

func DeleteTable(c *gin.Context) {
	docID := c.Param("id")
	tableID := c.Param("tid")
	userID := c.GetString("userId")

	var doc model.Document
	if err := db.GetDB().Where("id = ?", docID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", docID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	if member.Role == "viewer" {
		response.Error(c, 403, code.CodeNoEditPermission, "无编辑权限")
		return
	}

	var table model.Table
	if err := db.GetDB().Where("id = ? AND doc_id = ?", tableID, docID).First(&table).Error; err != nil {
		response.Error(c, 404, code.CodeTableNotFound, "表格不存在")
		return
	}

	var tableCount int64
	if err := db.GetDB().Model(&model.Table{}).Where("doc_id = ?", docID).Count(&tableCount).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	if tableCount <= 1 {
		response.Error(c, 400, code.CodeLastTableNotDel, "不能删除最后一个子表格")
		return
	}

	tx := db.GetDB().Begin()
	if err := tx.Where("table_id = ?", tableID).Delete(&model.Row{}).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	if err := tx.Where("table_id = ?", tableID).Delete(&model.Operation{}).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	if err := tx.Delete(&table).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	if err := tx.Model(&doc).Update("updated_at", db.GetDB().NowFunc()).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "服务器错误")
		return
	}

	response.Success(c, nil)
}
