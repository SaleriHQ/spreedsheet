package handler

import (
	"strings"

	"spreadsheet/api/internal/db"
	"spreadsheet/api/internal/model"
	"spreadsheet/api/internal/pkg/code"
	"spreadsheet/api/internal/pkg/pagination"
	"spreadsheet/api/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

func ListDocs(c *gin.Context) {
	userID := c.GetString("userId")
	p := pagination.GetPagination(c)

	var ownedDocs []model.Document
	if err := db.GetDB().Where("owner_id = ?", userID).Order("updated_at DESC").Find(&ownedDocs).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	var memberDocs []model.Document
	if err := db.GetDB().
		Joins("JOIN doc_members ON doc_members.doc_id = documents.id").
		Where("doc_members.user_id = ?", userID).
		Order("documents.updated_at DESC").
		Find(&memberDocs).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	ownedMap := make(map[string]bool)
	for _, doc := range ownedDocs {
		ownedMap[doc.ID] = true
	}

	var allDocs []model.Document
	for _, doc := range ownedDocs {
		allDocs = append(allDocs, doc)
	}
	for _, doc := range memberDocs {
		if !ownedMap[doc.ID] {
			allDocs = append(allDocs, doc)
		}
	}

	total := int64(len(allDocs))

	start := pagination.GetOffset(p)
	end := start + p.PageSize
	if start > len(allDocs) {
		allDocs = []model.Document{}
	} else if end > len(allDocs) {
		allDocs = allDocs[start:]
	} else {
		allDocs = allDocs[start:end]
	}

	response.Success(c, model.ListDocsResponse{
		Items:    allDocs,
		Total:    total,
		Page:     p.Page,
		PageSize: p.PageSize,
	})
}

func CreateDoc(c *gin.Context) {
	userID := c.GetString("userId")

	var req model.CreateDocRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "invalid params")
		return
	}

	name := req.Name
	if strings.TrimSpace(name) == "" {
		name = "Untitled Document"
	}

	icon := req.Icon
	if strings.TrimSpace(icon) == "" {
		icon = "📄"
	}

	tx := db.GetDB().Begin()

	doc := model.Document{
		OwnerID: userID,
		Name:    name,
		Icon:    icon,
	}
	if err := tx.Create(&doc).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	table := model.Table{
		DocID:   doc.ID,
		Name:    "Table 1",
		Columns: model.Columns{},
	}
	if err := tx.Create(&table).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	member := model.DocMember{
		DocID:  doc.ID,
		UserID: userID,
		Role:   "owner",
	}
	if err := tx.Create(&member).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	response.Success(c, model.DocumentWithTables{
		Document: doc,
		Tables:   []model.Table{table},
	})
}

func GetDoc(c *gin.Context) {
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

	response.Success(c, model.DocumentWithTables{
		Document: doc,
		Tables:   tables,
	})
}

func UpdateDoc(c *gin.Context) {
	docID := c.Param("id")
	userID := c.GetString("userId")

	var doc model.Document
	if err := db.GetDB().Where("id = ?", docID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	if doc.OwnerID != userID {
		response.Error(c, 403, code.CodeOwnerOnly, "仅文档所有者可执行此操作")
		return
	}

	var req model.UpdateDocRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "参数错误")
		return
	}

	if strings.TrimSpace(req.Name) == "" && req.Name != "" {
		response.Error(c, 400, code.CodeParamError, "名称不能为空")
		return
	}

	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Icon != "" {
		updates["icon"] = req.Icon
	}

	if len(updates) > 0 {
		if err := db.GetDB().Model(&doc).Updates(updates).Error; err != nil {
			response.Error(c, 500, code.CodeServerError, "server error")
			return
		}
	}

	response.Success(c, doc)
}

func DeleteDoc(c *gin.Context) {
	docID := c.Param("id")
	userID := c.GetString("userId")

	var doc model.Document
	if err := db.GetDB().Where("id = ?", docID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	if doc.OwnerID != userID {
		response.Error(c, 403, code.CodeOwnerOnly, "仅文档所有者可执行此操作")
		return
	}

	tx := db.GetDB().Begin()

	var tables []model.Table
	if err := tx.Where("doc_id = ?", docID).Find(&tables).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	for _, t := range tables {
		if err := tx.Where("table_id = ?", t.ID).Delete(&model.Row{}).Error; err != nil {
			tx.Rollback()
			response.Error(c, 500, code.CodeServerError, "server error")
			return
		}
		if err := tx.Where("table_id = ?", t.ID).Delete(&model.Operation{}).Error; err != nil {
			tx.Rollback()
			response.Error(c, 500, code.CodeServerError, "server error")
			return
		}
		if err := tx.Delete(&t).Error; err != nil {
			tx.Rollback()
			response.Error(c, 500, code.CodeServerError, "server error")
			return
		}
	}

	if err := tx.Where("doc_id = ?", docID).Delete(&model.DocMember{}).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	if err := tx.Where("doc_id = ?", docID).Delete(&model.DocCollabState{}).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	if err := tx.Delete(&doc).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	response.Success(c, nil)
}
