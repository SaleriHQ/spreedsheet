# 前端开发 API 对接文档（中文）

最后更新：2026-05-21  
适用后端：`apps/api` 当前实现版本

---

## 1. 基础约定

### 1.1 Base URL
- 本地开发：`http://localhost:8080`

### 1.2 鉴权方式
- 受保护接口统一使用：
  - `Authorization: Bearer <access_token>`

### 1.3 统一响应结构

```json
{
  "code": 0,
  "message": "",
  "data": {}
}
```

- `code = 0`：成功
- `code != 0`：业务失败（结合 HTTP 状态码判断）

---

## 2. 通用数据结构

## 2.1 User

```json
{
  "id": "string(uuid)",
  "email": "string",
  "name": "string",
  "avatar": "string"
}
```

## 2.2 Document

```json
{
  "id": "string(uuid)",
  "owner_id": "string(uuid)",
  "name": "string",
  "icon": "string",
  "created_at": "string(datetime)",
  "updated_at": "string(datetime)"
}
```

## 2.3 Column

```json
{
  "id": "string",
  "name": "string",
  "type": "text|number|select|multiSelect|date|checkbox|user|phone|email|url|attachment|autoNumber|formula|lookup",
  "width": 200,
  "frozen": false,
  "formula": "",
  "options": ["string"],
  "defaultValue": null
}
```

## 2.4 Table

```json
{
  "id": "string(uuid)",
  "doc_id": "string(uuid)",
  "name": "string",
  "columns": [],
  "frozen_rows": 0,
  "frozen_cols": 0,
  "created_at": "string(datetime)",
  "updated_at": "string(datetime)"
}
```

## 2.5 Row

```json
{
  "id": "string(uuid)",
  "table_id": "string(uuid)",
  "data": {
    "col_text": "hello",
    "col_number": 123
  },
  "created_by": "string(uuid)",
  "created_at": "string(datetime)",
  "updated_at": "string(datetime)"
}
```

---

## 3. 认证模块（Auth）

## 3.1 注册
- `POST /api/auth/register`

请求体：
```json
{
  "email": "test@example.com",
  "password": "Passw0rd123!",
  "name": "Tom"
}
```

成功 `data`：
```json
{
  "access_token": "string",
  "refresh_token": "string",
  "expires_in": 7200,
  "user": {
    "id": "uuid",
    "email": "test@example.com",
    "name": "Tom",
    "avatar": ""
  }
}
```

## 3.2 登录
- `POST /api/auth/login`

请求体：
```json
{
  "email": "test@example.com",
  "password": "Passw0rd123!"
}
```

成功 `data`：同注册

## 3.3 刷新 token
- `POST /api/auth/refresh`

请求体：
```json
{
  "refresh_token": "string"
}
```

成功 `data`：
```json
{
  "access_token": "string",
  "expires_in": 7200
}
```

## 3.4 获取当前用户
- `GET /api/auth/me`

成功 `data`：`User`

---

## 4. 文档模块（Documents）

## 4.1 获取文档列表
- `GET /api/docs?page=1&pageSize=20`

成功 `data`：
```json
{
  "items": [],
  "total": 1,
  "page": 1,
  "pageSize": 20
}
```

## 4.2 创建文档
- `POST /api/docs`

请求体：
```json
{
  "name": "项目文档",
  "icon": "📄"
}
```

成功 `data`：
```json
{
  "document": {},
  "tables": [
    {}
  ]
}
```

说明：创建后端会自动创建一个默认子表。

## 4.3 获取文档详情
- `GET /api/docs/:id`

成功 `data`：同创建文档返回结构（`document + tables`）

## 4.4 更新文档
- `PUT /api/docs/:id`

请求体：
```json
{
  "name": "新名称",
  "icon": "🧪"
}
```

成功 `data`：`Document`

## 4.5 删除文档
- `DELETE /api/docs/:id`

成功 `data`：`null`

---

## 5. 子表模块（Tables）

## 5.1 获取文档下子表
- `GET /api/docs/:id/tables`

成功 `data`：`Table[]`

## 5.2 创建子表
- `POST /api/docs/:id/tables`

请求体：
```json
{
  "name": "Secondary"
}
```

成功 `data`：`Table`

## 5.3 更新子表（通用）
- `PUT /api/docs/:id/tables/:tid`

请求体（直接更新字段）：
```json
{
  "name": "新表名",
  "columns": [],
  "frozenRows": 0,
  "frozenCols": 0
}
```

成功 `data`：`Table`

## 5.4 更新子表（列操作 action 模式）

### 5.4.1 添加列
```json
{
  "action": "addColumn",
  "column": {
    "id": "col_text",
    "name": "Text",
    "type": "text",
    "width": 200,
    "frozen": false
  }
}
```

### 5.4.2 更新列
```json
{
  "action": "updateColumn",
  "column": {
    "id": "col_text",
    "name": "Text2",
    "type": "text",
    "width": 220,
    "frozen": false
  }
}
```

### 5.4.3 删除列
```json
{
  "action": "deleteColumn",
  "columnId": "col_text"
}
```

### 5.4.4 更新列宽
```json
{
  "action": "updateColumnWidth",
  "columnId": "col_text",
  "width": 240
}
```

## 5.5 删除子表
- `DELETE /api/docs/:id/tables/:tid`

成功 `data`：`null`

注意：不能删除文档最后一张表。

---

## 6. 行数据模块（Rows）

## 6.1 获取行列表
- `GET /api/tables/:tid/rows?page=1&pageSize=20`

支持查询参数：
- `page`, `pageSize`
- `sort`, `order`
- `filter`（JSON 字符串）
- `groupBy`

成功 `data`：
```json
{
  "rows": [],
  "total": 1,
  "page": 1,
  "pageSize": 20,
  "grouped": {}
}
```

## 6.2 新建单行
- `POST /api/tables/:tid/rows`

请求体：
```json
{
  "data": {
    "col_text": "hello",
    "col_number": 123,
    "col_checkbox": true
  }
}
```

成功 `data`：`Row`

## 6.3 更新单行
- `PUT /api/tables/:tid/rows/:rid`

请求体：
```json
{
  "data": {
    "col_text": "updated"
  }
}
```

成功 `data`：`Row`

## 6.4 删除单行
- `DELETE /api/tables/:tid/rows/:rid`

成功 `data`：`null`

## 6.5 批量新增
- `POST /api/tables/:tid/rows/batch`

请求体：
```json
{
  "rows": [
    { "data": { "col_text": "a" } },
    { "data": { "col_text": "b" } }
  ]
}
```

成功 `data`：
```json
{
  "rows": []
}
```

## 6.6 批量更新
- `PUT /api/tables/:tid/rows/batch`

请求体：
```json
{
  "rowIds": ["row-id-1", "row-id-2"],
  "data": {
    "col_text": "batch_updated"
  }
}
```

成功 `data`：
```json
{
  "updated": 2
}
```

## 6.7 批量删除
- `DELETE /api/tables/:tid/rows/batch`

请求体：
```json
{
  "rowIds": ["row-id-1", "row-id-2"]
}
```

成功 `data`：
```json
{
  "deleted": 2
}
```

---

## 7. 列选项接口（Column Options）

## 7.1 获取列选项
- `GET /api/tables/:tid/columns/:cid/options`

成功 `data`：
```json
{
  "columnId": "col_status",
  "options": ["todo", "doing", "done"]
}
```

注意：
- 当列类型不是 `select` / `multiSelect` 时，返回 `400`。

---

## 8. 上传模块（Upload）

## 8.1 通用文件上传
- `POST /api/upload`
- `Content-Type: multipart/form-data`
- 表单字段：
  - `file`（必填，文件类型）

成功 `data`：
```json
{
  "fileId": "uuid",
  "filename": "demo.png",
  "url": "/uploads/files/2026/05/xxx.png",
  "size": 12345,
  "mimeType": "image/png"
}
```

## 8.2 头像上传
- `POST /api/upload/avatar`
- `Content-Type: multipart/form-data`
- 表单字段：
  - `file`（必填，图片，<=2MB）

成功 `data`：同上传结构

---

## 9. 用户搜索

## 9.1 搜索用户
- `GET /api/users/search?q=test&limit=10`

成功 `data`：`User[]`

---

## 10. 协作 WebSocket

- 主路径：`GET /api/collab/:docId`
- 兼容路径：`GET /collab/:docId`

鉴权规则：
- 需要 access token
- 需要文档成员权限

---

## 11. 常用错误码与状态码

HTTP 状态码语义：
- `200` 成功
- `400` 参数或业务输入错误
- `401` 未登录或 token 无效
- `403` 有登录但无权限
- `404` 资源不存在
- `500` 服务端错误

常见业务码（示例）：
- `40101` token 无效
- `40301` 无文档权限
- `40302` 无编辑权限
- `40303` 仅 owner 可操作
- `40401` 文档不存在
- `40402` 表不存在
- `40403` 行不存在
- `40001` 参数错误
- `40005` 类型不匹配 / 字段校验失败（具体看 message）

---

## 12. 前端接入建议

1. 全局请求拦截：自动注入 `Authorization`。  
2. 收到 `401` 时尝试 `refresh`，失败则跳登录。  
3. 表格列与行数据联动：`row.data` 的 key 必须来自 `table.columns[].id`。  
4. 上传接口用 `form-data + file`，不要手动写固定 `Content-Type`。  
5. 对 `code != 0` 的响应，优先展示后端 `message`。

