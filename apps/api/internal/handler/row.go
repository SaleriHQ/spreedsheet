package handler

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"

	"spreadsheet/api/internal/db"
	"spreadsheet/api/internal/model"
	"spreadsheet/api/internal/pkg/code"
	"spreadsheet/api/internal/pkg/pagination"
	"spreadsheet/api/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

var colIDRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

func cloneJSONMap(src model.JSONMap) model.JSONMap {
	if src == nil {
		return model.JSONMap{}
	}
	b, err := json.Marshal(src)
	if err != nil {
		dst := make(model.JSONMap, len(src))
		for k, v := range src {
			dst[k] = v
		}
		return dst
	}
	var dst model.JSONMap
	if err := json.Unmarshal(b, &dst); err != nil {
		dst = make(model.JSONMap, len(src))
		for k, v := range src {
			dst[k] = v
		}
	}
	return dst
}

func BuildBatchDeletePayload(rowIDs []string, rows []model.Row) map[string]interface{} {
	rowSnapshots := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		rowSnapshots = append(rowSnapshots, map[string]interface{}{
			"id":         row.ID,
			"table_id":   row.TableID,
			"data":       row.Data,
			"created_by": row.CreatedBy,
			"created_at": row.CreatedAt,
			"updated_at": row.UpdatedAt,
		})
	}

	return map[string]interface{}{
		"row_ids":       rowIDs,
		"deleted_count": len(rows),
		"rows_snapshot": rowSnapshots,
	}
}

func ListRows(c *gin.Context) {
	tableID := c.Param("tid")
	userID := c.GetString("userId")

	var table model.Table
	if err := db.GetDB().Where("id = ?", tableID).First(&table).Error; err != nil {
		response.Error(c, 404, code.CodeTableNotFound, "表格不存在")
		return
	}

	var doc model.Document
	if err := db.GetDB().Where("id = ?", table.DocID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", table.DocID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	p := pagination.GetRowsPagination(c)

	query := db.GetDB().Model(&model.Row{}).Where("table_id = ?", tableID)

	filterJSON := c.Query("filter")
	if filterJSON != "" {
		var filter map[string]interface{}
		if err := json.Unmarshal([]byte(filterJSON), &filter); err != nil {
			response.Error(c, 400, code.CodeParamError, "无效的筛选条件")
			return
		}
		for colID, value := range filter {
			if !colIDRegex.MatchString(colID) {
				response.Error(c, 400, code.CodeParamError, "invalid filter column")
				return
			}
			found := false
			for _, col := range table.Columns {
				if col.ID == colID {
					found = true
					break
				}
			}
			if !found {
				response.Error(c, 400, code.CodeParamError, "filter column not found")
				return
			}
			query = query.Where(fmt.Sprintf("data->>'%s' = ?", colID), fmt.Sprintf("%v", value))
		}
	}

	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")

	sortField := sort
	if sort != "created_at" {
		found := false
		for _, col := range table.Columns {
			if col.ID == sort {
				if !colIDRegex.MatchString(sort) {
					response.Error(c, 400, code.CodeParamError, "invalid sort field")
					return
				}
				found = true
				if col.Type == "number" {
					sortField = fmt.Sprintf("(data->>'%s')::numeric", sort)
				} else if col.Type == "checkbox" {
					sortField = fmt.Sprintf("(data->>'%s')::boolean", sort)
				} else {
					sortField = fmt.Sprintf("data->>'%s'", sort)
				}
				break
			}
		}
		if !found {
			sortField = "created_at"
		}
	}

	if order != "asc" {
		order = "desc"
	}
	query = query.Order(fmt.Sprintf("%s %s", sortField, order))

	var total int64
	if err := query.Count(&total).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	var rows []model.Row
	offset := pagination.GetOffset(p)
	if err := query.Offset(offset).Limit(p.PageSize).Find(&rows).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	result := model.ListRowsResponse{
		Rows:     rows,
		Total:    total,
		Page:     p.Page,
		PageSize: p.PageSize,
		Grouped:  map[string][]Row{},
	}

	if groupBy := c.Query("groupBy"); groupBy != "" {
		grouped := make(map[string][]model.Row)
		for _, row := range rows {
			val, ok := row.Data[groupBy]
			key := "__empty__"
			if ok && val != nil && val != "" {
				key = fmt.Sprintf("%v", val)
			}
			grouped[key] = append(grouped[key], row)
		}
		result.Grouped = grouped
	}

	response.Success(c, result)
}

func CreateRow(c *gin.Context) {
	tableID := c.Param("tid")
	userID := c.GetString("userId")

	var table model.Table
	if err := db.GetDB().Where("id = ?", tableID).First(&table).Error; err != nil {
		response.Error(c, 404, code.CodeTableNotFound, "表格不存在")
		return
	}

	var doc model.Document
	if err := db.GetDB().Where("id = ?", table.DocID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", table.DocID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	if member.Role == "viewer" {
		response.Error(c, 403, code.CodeNoEditPermission, "无编辑权限")
		return
	}

	var req model.CreateRowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "参数错误")
		return
	}

	if err := ValidateRowData(req.Data, table.Columns); err != nil {
		response.Error(c, 400, code.CodeTypeMismatch, err.Error())
		return
	}

	autoNumber := 1
	var maxRow model.Row
	if err := db.GetDB().Where("table_id = ?", tableID).Order("created_at DESC").First(&maxRow).Error; err == nil {
		if val, ok := maxRow.Data["_autoNumber"]; ok {
			if _, err := fmt.Sscanf(fmt.Sprintf("%v", val), "%d", &autoNumber); err == nil {
				autoNumber++
			}
		}
	}

	for _, col := range table.Columns {
		if col.Type == "autoNumber" {
			req.Data["_autoNumber"] = autoNumber
			break
		}
	}

	row := model.Row{
		TableID:   tableID,
		Data:      req.Data,
		CreatedBy: userID,
	}

	if err := db.GetDB().Create(&row).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	operation := model.Operation{
		TableID: tableID,
		UserID:  userID,
		Type:    "row.create",
		Payload: map[string]interface{}{"row_id": row.ID},
	}
	if err := db.GetDB().Create(&operation).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	response.Success(c, row)
}

func UpdateRow(c *gin.Context) {
	tableID := c.Param("tid")
	rowID := c.Param("rid")
	userID := c.GetString("userId")

	var table model.Table
	if err := db.GetDB().Where("id = ?", tableID).First(&table).Error; err != nil {
		response.Error(c, 404, code.CodeTableNotFound, "表格不存在")
		return
	}

	var doc model.Document
	if err := db.GetDB().Where("id = ?", table.DocID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", table.DocID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	if member.Role == "viewer" {
		response.Error(c, 403, code.CodeNoEditPermission, "无编辑权限")
		return
	}

	var row model.Row
	if err := db.GetDB().Where("id = ? AND table_id = ?", rowID, tableID).First(&row).Error; err != nil {
		response.Error(c, 404, code.CodeRowNotFound, "行不存在")
		return
	}

	var req model.UpdateRowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "参数错误")
		return
	}

	if err := ValidateRowData(req.Data, table.Columns); err != nil {
		response.Error(c, 400, code.CodeTypeMismatch, err.Error())
		return
	}

	beforeData := cloneJSONMap(row.Data)
	for k, v := range req.Data {
		row.Data[k] = v
	}

	if err := db.GetDB().Model(&row).Updates(map[string]interface{}{
		"data": row.Data,
	}).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	operation := model.Operation{
		TableID: tableID,
		UserID:  userID,
		Type:    "row.update",
		Payload: map[string]interface{}{
			"row_id": row.ID,
			"before": beforeData,
			"after":  row.Data,
		},
	}
	if err := db.GetDB().Create(&operation).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	response.Success(c, row)
}

func DeleteRow(c *gin.Context) {
	tableID := c.Param("tid")
	rowID := c.Param("rid")
	userID := c.GetString("userId")

	var table model.Table
	if err := db.GetDB().Where("id = ?", tableID).First(&table).Error; err != nil {
		response.Error(c, 404, code.CodeTableNotFound, "表格不存在")
		return
	}

	var doc model.Document
	if err := db.GetDB().Where("id = ?", table.DocID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", table.DocID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	if member.Role == "viewer" {
		response.Error(c, 403, code.CodeNoEditPermission, "无编辑权限")
		return
	}

	var row model.Row
	if err := db.GetDB().Where("id = ? AND table_id = ?", rowID, tableID).First(&row).Error; err != nil {
		response.Error(c, 404, code.CodeRowNotFound, "行不存在")
		return
	}

	operation := model.Operation{
		TableID: tableID,
		UserID:  userID,
		Type:    "row.delete",
		Payload: map[string]interface{}{
			"row": row,
		},
	}

	tx := db.GetDB().Begin()
	if err := tx.Create(&operation).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	if err := tx.Delete(&row).Error; err != nil {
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

func BatchCreateRows(c *gin.Context) {
	tableID := c.Param("tid")
	userID := c.GetString("userId")

	var table model.Table
	if err := db.GetDB().Where("id = ?", tableID).First(&table).Error; err != nil {
		response.Error(c, 404, code.CodeTableNotFound, "表格不存在")
		return
	}

	var doc model.Document
	if err := db.GetDB().Where("id = ?", table.DocID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", table.DocID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	if member.Role == "viewer" {
		response.Error(c, 403, code.CodeNoEditPermission, "无编辑权限")
		return
	}

	var req model.BatchRowsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "参数错误")
		return
	}

	if len(req.Rows) == 0 {
		response.Error(c, 400, code.CodeParamError, "rows不能为空")
		return
	}

	if len(req.Rows) > 1000 {
		response.Error(c, 400, code.CodeParamError, "单次最多创建1000行")
		return
	}

	for i, rowReq := range req.Rows {
		if err := ValidateRowData(rowReq.Data, table.Columns); err != nil {
			response.Error(c, 400, code.CodeTypeMismatch, fmt.Sprintf("第%d行: %s", i+1, err.Error()))
			return
		}
	}

	tx := db.GetDB().Begin()

	var rows []model.Row
	for _, rowReq := range req.Rows {
		row := model.Row{
			TableID:   tableID,
			Data:      rowReq.Data,
			CreatedBy: userID,
		}
		if err := tx.Create(&row).Error; err != nil {
			tx.Rollback()
			response.Error(c, 500, code.CodeServerError, "server error")
			return
		}
		rows = append(rows, row)
	}

	operation := model.Operation{
		TableID: tableID,
		UserID:  userID,
		Type:    "row.batch_create",
		Payload: map[string]interface{}{
			"row_count": len(rows),
		},
	}
	if err := tx.Create(&operation).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "服务器错误")
		return
	}

	response.Success(c, model.BatchCreateResponse{Rows: rows})
}

func BatchUpdateRows(c *gin.Context) {
	tableID := c.Param("tid")
	userID := c.GetString("userId")

	var table model.Table
	if err := db.GetDB().Where("id = ?", tableID).First(&table).Error; err != nil {
		response.Error(c, 404, code.CodeTableNotFound, "表格不存在")
		return
	}

	var doc model.Document
	if err := db.GetDB().Where("id = ?", table.DocID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", table.DocID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	if member.Role == "viewer" {
		response.Error(c, 403, code.CodeNoEditPermission, "无编辑权限")
		return
	}

	var req model.BatchUpdateRowsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "参数错误")
		return
	}

	if len(req.RowIDs) == 0 {
		response.Error(c, 400, code.CodeParamError, "rowIds不能为空")
		return
	}

	if err := ValidateRowData(req.Data, table.Columns); err != nil {
		response.Error(c, 400, code.CodeTypeMismatch, err.Error())
		return
	}

	var existingRows []model.Row
	if err := db.GetDB().Where("id IN ? AND table_id = ?", req.RowIDs, tableID).Find(&existingRows).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}
	if len(existingRows) != len(req.RowIDs) {
		response.Error(c, 404, code.CodeRowNotFound, "one or more rows not found in table")
		return
	}

	tx := db.GetDB().Begin()

	for _, rowID := range req.RowIDs {
		var row model.Row
		if err := tx.Where("id = ? AND table_id = ?", rowID, tableID).First(&row).Error; err != nil {
			tx.Rollback()
			response.Error(c, 404, code.CodeRowNotFound, "row not found")
			return
		}
		for k, v := range req.Data {
			row.Data[k] = v
		}
		if err := tx.Model(&row).Updates(map[string]interface{}{
			"data": row.Data,
		}).Error; err != nil {
			tx.Rollback()
			response.Error(c, 500, code.CodeServerError, "server error")
			return
		}
	}

	operation := model.Operation{
		TableID: tableID,
		UserID:  userID,
		Type:    "row.batch_update",
		Payload: map[string]interface{}{
			"row_ids": req.RowIDs,
			"data":    req.Data,
		},
	}
	if err := tx.Create(&operation).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "服务器错误")
		return
	}

	response.Success(c, model.BatchUpdateResponse{Updated: len(req.RowIDs)})
}

func BatchDeleteRows(c *gin.Context) {
	tableID := c.Param("tid")
	userID := c.GetString("userId")

	var table model.Table
	if err := db.GetDB().Where("id = ?", tableID).First(&table).Error; err != nil {
		response.Error(c, 404, code.CodeTableNotFound, "表格不存在")
		return
	}

	var doc model.Document
	if err := db.GetDB().Where("id = ?", table.DocID).First(&doc).Error; err != nil {
		response.Error(c, 404, code.CodeDocNotFound, "文档不存在")
		return
	}

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", table.DocID, userID).First(&member).Error; err != nil {
		response.Error(c, 403, code.CodeNoDocPermission, "无文档权限")
		return
	}

	if member.Role == "viewer" {
		response.Error(c, 403, code.CodeNoEditPermission, "无编辑权限")
		return
	}

	var req model.BatchDeleteRowsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, code.CodeParamError, "参数错误")
		return
	}

	if len(req.RowIDs) == 0 {
		response.Error(c, 400, code.CodeParamError, "rowIds不能为空")
		return
	}

	var rows []model.Row
	if err := db.GetDB().Where("id IN ? AND table_id = ?", req.RowIDs, tableID).Find(&rows).Error; err != nil {
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	tx := db.GetDB().Begin()

	operation := model.Operation{
		TableID: tableID,
		UserID:  userID,
		Type:    "row.batch_delete",
		Payload: BuildBatchDeletePayload(req.RowIDs, rows),
	}
	if err := tx.Create(&operation).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	if err := tx.Where("id IN ? AND table_id = ?", req.RowIDs, tableID).Delete(&model.Row{}).Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "server error")
		return
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		response.Error(c, 500, code.CodeServerError, "服务器错误")
		return
	}

	response.Success(c, model.BatchDeleteResponse{Deleted: len(rows)})
}

func ValidateRowData(data map[string]interface{}, columns []model.Column) error {
	colMap := make(map[string]model.Column)
	for _, col := range columns {
		colMap[col.ID] = col
	}

	for colID, value := range data {
		col, ok := colMap[colID]
		if !ok {
			return fmt.Errorf("column %s does not exist", colID)
		}

		if value == nil {
			continue
		}

		switch col.Type {
		case "text", "phone", "user":
			if _, ok := value.(string); !ok {
				return fmt.Errorf("column %s must be a string", col.Name)
			}
		case "number":
			switch v := value.(type) {
			case float64, int, int64:
			case string:
				if v == "" {
					return fmt.Errorf("column %s cannot be an empty string", col.Name)
				}
			default:
				return fmt.Errorf("column %s must be a number", col.Name)
			}
		case "select":
			val, ok := value.(string)
			if !ok {
				return fmt.Errorf("column %s must be a string", col.Name)
			}
			if len(col.Options) > 0 {
				found := false
				for _, opt := range col.Options {
					if opt == val {
						found = true
						break
					}
				}
				if !found {
					return fmt.Errorf("column %s value is not in options", col.Name)
				}
			}
		case "multiSelect":
			vals, ok := value.([]interface{})
			if !ok {
				return fmt.Errorf("column %s must be an array", col.Name)
			}
			for _, v := range vals {
				val, ok := v.(string)
				if !ok {
					return fmt.Errorf("column %s array element must be a string", col.Name)
				}
				if len(col.Options) > 0 {
					found := false
					for _, opt := range col.Options {
						if opt == val {
							found = true
							break
						}
					}
					if !found {
						return fmt.Errorf("column %s value is not in options", col.Name)
					}
				}
			}
		case "date":
			val, ok := value.(string)
			if !ok {
				return fmt.Errorf("column %s must be a date string", col.Name)
			}
			_, err := ParseDate(val)
			if err != nil {
				return fmt.Errorf("column %s date format is invalid", col.Name)
			}
		case "checkbox":
			if _, ok := value.(bool); !ok {
				return fmt.Errorf("column %s must be a boolean", col.Name)
			}
		case "email":
			val, ok := value.(string)
			if !ok {
				return fmt.Errorf("column %s must be a string", col.Name)
			}
			if _, err := mail.ParseAddress(val); err != nil {
				return fmt.Errorf("column %s email format is invalid", col.Name)
			}
		case "url":
			val, ok := value.(string)
			if !ok {
				return fmt.Errorf("column %s must be a string", col.Name)
			}
			if _, err := url.ParseRequestURI(val); err != nil {
				return fmt.Errorf("column %s URL format is invalid", col.Name)
			}
		case "attachment":
			if _, ok := value.([]interface{}); !ok {
				return fmt.Errorf("column %s must be an array", col.Name)
			}
		case "formula":
			val, ok := value.(string)
			if !ok {
				return fmt.Errorf("column %s must be a string", col.Name)
			}
			if !strings.HasPrefix(val, "=") {
				return fmt.Errorf("column %s formula must start with '='", col.Name)
			}
		case "autoNumber":
			return fmt.Errorf("column %s is server-managed and cannot be written by client", col.Name)
		case "lookup":
			continue
		}
	}

	return nil
}

var dateRegex = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}`)

func ParseDate(s string) (string, error) {
	if dateRegex.MatchString(s) {
		return s, nil
	}
	return "", fmt.Errorf("invalid date format")
}

type Row = model.Row
