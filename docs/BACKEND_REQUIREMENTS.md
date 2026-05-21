# 在线协作多维表格 - 后端开发需求说明

> 本文档用于交给 Claude 或其他 AI 编码工具完成后端开发。需求来源于 `docs/SPEC.md`、`docs/FUNCTION.md`、`docs/CHECKLIST.md`，并补充了后端实现边界、权限规则、数据校验、测试策略和验收标准。

---

## 1. 开发目标

后端需要先于前端完整实现，为之后 Vue 前端开发提供稳定 API。

本阶段后端目标：

- 基于 Go + Gin + GORM + PostgreSQL 实现 HTTP API。
- 提供认证、文档、子表格、行数据、批量操作、上传、基础协同 WebSocket 能力。
- 使用 PostgreSQL JSONB 存储动态列和行数据。
- 使用 GORM AutoMigrate 管理数据库结构。
- 编写合理测试，覆盖真实业务行为，而不是只按固定返回值写测试。
- 保持 MVP 优先，不做过度抽象，不引入 Repository 层。

后端代码位置：

```text
apps/api/
├── cmd/
│   └── main.go
├── internal/
│   ├── config/
│   ├── model/
│   ├── handler/
│   ├── middleware/
│   ├── collab/
│   └── pkg/
├── .air.toml
├── go.mod
└── go.sum
```

---

## 2. 技术约束

### 2.1 技术栈

- Go 1.21+
- Gin
- GORM
- PostgreSQL 16+，当前本机可使用 PostgreSQL 18.x
- JWT
- bcrypt
- UUID
- JSONB
- WebSocket

### 2.2 开发原则

- 按功能分文件：`auth.go`、`doc.go`、`table.go`、`row.go`、`upload.go`。
- Handler 可以直接使用 GORM，不需要 Repository 层。
- 公共逻辑可放入 `pkg`，例如响应、错误码、JWT、分页、校验。
- 业务逻辑要清晰，不要为了“架构感”拆太多层。
- 所有写操作需要检查权限。
- 所有接口需要统一响应格式。
- 所有数据库写入需要合理使用事务。

### 2.3 AI 开发协作约定

Claude 开发时可以自行决定普通实现细节，但遇到以下情况必须暂停并询问用户：

- 是否修改接口路径或响应结构。
- 是否引入新框架、新数据库、新消息队列、新缓存。
- 是否改变认证策略，例如改成 session、OAuth、第三方登录。
- 是否改变数据表核心结构，例如不用 JSONB 存行数据。
- 是否删除已有功能需求。
- 是否降低测试覆盖范围。
- 是否需要实现超出本文档的 P2 功能。

Claude 不需要询问用户的情况：

- 文件拆分、函数命名、私有辅助函数设计。
- 单元测试和集成测试的组织方式。
- 错误消息文案的轻微调整。
- GORM tag、索引、约束的合理补充。
- 为了通过测试修复实现中的 bug。

---

## 3. 环境变量

后端应支持从 `.env` 或系统环境变量读取配置。

建议环境变量：

```env
APP_ENV=development
APP_PORT=8080

DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=spreadsheet
DB_SSLMODE=disable

JWT_SECRET=change_me
JWT_ACCESS_TTL_MINUTES=120
JWT_REFRESH_TTL_HOURS=168

UPLOAD_DIR=uploads
UPLOAD_MAX_SIZE_MB=10
```

配置要求：

- 本地开发默认端口为 `8080`。
- 如果环境变量缺失，应使用开发默认值，但数据库密码和 JWT_SECRET 在生产环境不允许为空。
- 数据库连接失败时应用启动失败，并输出清晰错误。
- 应用启动时执行 AutoMigrate。

---

## 4. 统一响应和错误规范

### 4.1 成功响应

```json
{
  "code": 0,
  "message": "",
  "data": {}
}
```

### 4.2 错误响应

```json
{
  "code": 40001,
  "message": "参数错误",
  "data": null
}
```

### 4.3 HTTP 状态码

| HTTP 状态码 | 场景 |
|---|---|
| 200 | 成功 |
| 400 | 参数错误、业务校验失败 |
| 401 | 未登录、Token 无效、Token 过期 |
| 403 | 已登录但无权限 |
| 404 | 资源不存在 |
| 500 | 服务端未知错误 |

### 4.4 业务错误码

| code | 含义 |
|---|---|
| 0 | 成功 |
| 40001 | 参数错误 |
| 40002 | 邮箱格式错误 |
| 40003 | 密码格式错误 |
| 40004 | 邮箱已存在 |
| 40005 | 数据类型不匹配 |
| 40006 | 不能删除最后一个子表格 |
| 40007 | 文件大小超限 |
| 40008 | 文件类型不支持 |
| 40101 | Token 无效 |
| 40102 | Token 过期 |
| 40103 | Refresh Token 无效 |
| 40301 | 无文档权限 |
| 40302 | 无编辑权限 |
| 40303 | 仅 owner 可执行 |
| 40401 | 文档不存在 |
| 40402 | 表格不存在 |
| 40403 | 行不存在 |
| 40404 | 用户不存在 |
| 50001 | 服务端错误 |

---

## 5. 数据模型

### 5.1 users

用途：保存用户账号。

字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| id | string UUID | 主键 |
| email | string | 唯一，登录账号 |
| password | string | bcrypt hash |
| name | string | 显示名 |
| avatar | string | 用户头像图片相对地址，可为空 |
| created_at | timestamp | 创建时间 |
| updated_at | timestamp | 更新时间 |

约束：

- `email` 唯一。
- `email` 统一转小写存储。
- `password` 不能返回给前端。
- `avatar` 只保存服务端上传目录下的相对地址，例如 `/uploads/avatars/2026/05/avatar_uuid.png`，不保存第三方绝对 URL。

### 5.2 documents

用途：保存文档元信息。

字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| id | string UUID | 主键 |
| owner_id | string UUID | 创建者 |
| name | string | 文档名称 |
| icon | string | 文档图标 |
| created_at | timestamp | 创建时间 |
| updated_at | timestamp | 更新时间 |

默认值：

- `name`: `未命名文档`
- `icon`: `📄`

### 5.3 doc_members

用途：保存用户对文档的权限。

字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| id | string UUID | 主键 |
| doc_id | string UUID | 文档 ID |
| user_id | string UUID | 用户 ID |
| role | string | `owner` / `editor` / `viewer` |
| created_at | timestamp | 创建时间 |
| updated_at | timestamp | 更新时间 |

约束：

- `(doc_id, user_id)` 唯一。
- 文档创建者必须同时拥有一条 `owner` 成员记录。

### 5.4 tables

用途：一个文档下的多个子表格。

字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| id | string UUID | 主键 |
| doc_id | string UUID | 所属文档 |
| name | string | 表格名 |
| columns | JSONB | 列定义数组 |
| frozen_rows | int | 冻结行数 |
| frozen_cols | int | 冻结列数 |
| created_at | timestamp | 创建时间 |
| updated_at | timestamp | 更新时间 |

默认值：

- `name`: `表1` 或自动递增的 `表N`
- `columns`: `[]`
- `frozen_rows`: `0`
- `frozen_cols`: `0`

列结构：

```json
{
  "id": "col_xxx",
  "name": "字段名",
  "type": "text",
  "width": 200,
  "frozen": false,
  "formula": "",
  "options": [],
  "defaultValue": null
}
```

支持列类型：

| 类型 | 说明 |
|---|---|
| text | 文本 |
| number | 数字 |
| select | 单选 |
| multiSelect | 多选 |
| date | 日期 |
| checkbox | 布尔 |
| user | 用户 ID |
| phone | 手机号文本 |
| email | 邮箱文本 |
| url | URL 文本 |
| attachment | 附件数组 |
| autoNumber | 自动编号 |
| formula | 公式 |
| lookup | 查找引用，P2 可延后 |

### 5.5 rows

用途：保存表格行数据。

字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| id | string UUID | 主键 |
| table_id | string UUID | 所属子表格 |
| data | JSONB | 行数据 |
| created_by | string UUID | 创建用户 |
| created_at | timestamp | 创建时间 |
| updated_at | timestamp | 更新时间 |

行数据格式：

```json
{
  "col_001": "苹果",
  "col_002": 100,
  "col_003": true
}
```

### 5.6 operations

用途：保存操作历史，为后续撤销、审计、协同历史留基础。

字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| id | string UUID | 主键 |
| table_id | string UUID | 所属表格 |
| user_id | string UUID | 操作者 |
| type | string | 操作类型 |
| payload | JSONB | 操作内容 |
| created_at | timestamp | 创建时间 |

操作类型建议：

- `row.create`
- `row.update`
- `row.delete`
- `row.batch_create`
- `row.batch_update`
- `row.batch_delete`
- `table.update`

### 5.7 doc_collab_states

用途：保存 Yjs 二进制状态快照。

字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| id | string UUID | 主键 |
| doc_id | string UUID | 文档 ID，唯一 |
| state | bytea | Yjs 状态 |
| updated_at | timestamp | 更新时间 |

---

## 6. 权限模型

### 6.1 角色

| 角色 | 权限 |
|---|---|
| owner | 查看、编辑、删除文档、管理成员 |
| editor | 查看、编辑文档内容 |
| viewer | 仅查看 |

### 6.2 权限规则

所有受保护接口必须先认证。

文档权限：

- `ListDocs`: 返回当前用户是 owner 或成员的文档。
- `CreateDoc`: 登录用户可创建。
- `GetDoc`: owner/editor/viewer 可访问。
- `UpdateDoc`: 仅 owner。
- `DeleteDoc`: 仅 owner。

表格权限：

- `ListTables`: owner/editor/viewer。
- `CreateTable`: owner/editor。
- `UpdateTable`: owner/editor。
- `DeleteTable`: owner/editor，但不能删除最后一个子表格。

行权限：

- `ListRows`: owner/editor/viewer。
- `CreateRow`: owner/editor。
- `UpdateRow`: owner/editor。
- `DeleteRow`: owner/editor。
- 批量操作：owner/editor。

上传权限：

- 需要登录。
- MVP 阶段不强制绑定文档权限，但上传后写入单元格时会通过行更新权限控制。

协同权限：

- WebSocket 连接必须验证 token。
- 只有文档成员可以加入对应文档房间。
- viewer 可以接收同步和 awareness，但不应允许通过 HTTP 写入数据。

---

## 7. API 需求

### 7.1 健康检查

#### GET `/health`

用途：确认服务存活。

认证：否。

响应：

```json
{
  "ok": true
}
```

测试：

- 服务启动后返回 200。
- 不依赖数据库也能返回，便于区分服务故障和数据库故障。

---

## 8. 认证模块

### 8.1 POST `/api/auth/register`

用途：注册用户并自动登录。

认证：否。

请求：

```json
{
  "email": "user@example.com",
  "password": "123456",
  "name": "张三"
}
```

业务流程：

1. 读取 JSON body。
2. 校验 email 格式。
3. 校验 password 长度不少于 6。
4. 校验 name 非空，最大长度建议 50。
5. email 转小写。
6. 查询 email 是否已存在。
7. 使用 bcrypt hash 密码。
8. 创建 users 记录。
9. 生成 access token 和 refresh token。
10. 返回 token 和用户信息。

响应：

```json
{
  "code": 0,
  "message": "",
  "data": {
    "access_token": "jwt",
    "refresh_token": "jwt",
    "expires_in": 7200,
    "user": {
      "id": "uuid",
      "email": "user@example.com",
      "name": "张三",
      "avatar": "/uploads/avatars/2026/05/avatar_uuid.png"
    }
  }
}
```

测试设计：

- 使用随机 email 注册成功，断言数据库中密码不是明文。
- 使用大写 email 注册，再用小写 email 查询，断言去重生效。
- 重复 email 返回 400，不创建第二条用户。
- email 无 `@` 返回 40002。
- password 长度小于 6 返回 40003。
- name 为空返回 40001。
- 响应中不能包含 password 字段。

### 8.2 POST `/api/auth/login`

用途：用户登录。

认证：否。

请求：

```json
{
  "email": "user@example.com",
  "password": "123456"
}
```

业务流程：

1. 校验参数。
2. email 转小写。
3. 根据 email 查询用户。
4. 使用 bcrypt 比对密码。
5. 成功则生成 access token 和 refresh token。
6. 返回 token 和用户信息。

测试设计：

- 正确账号密码返回 token。
- 密码错误返回 401，不能泄露是密码错还是账号错。
- 用户不存在返回 401。
- email 大小写不影响登录。
- 响应中不能包含 password。

### 8.3 POST `/api/auth/refresh`

用途：用 refresh token 换取新 access token。

认证：否。

请求：

```json
{
  "refresh_token": "jwt"
}
```

业务流程：

1. 校验 refresh token 存在。
2. 验证签名、类型、过期时间。
3. 提取 userId。
4. 查询用户仍然存在。
5. 生成新的 access token。
6. 返回新 access token。

测试设计：

- 合法 refresh token 返回新的 access token。
- access token 传入 refresh 接口时返回 40103。
- 伪造 token 返回 40103。
- 用户被删除后 refresh 返回 40404 或 40103，二选一但需保持一致。

### 8.4 GET `/api/auth/me`

用途：获取当前用户信息。

认证：是。

业务流程：

1. AuthMiddleware 解析 userId。
2. 查询用户。
3. 返回用户基础信息。

测试设计：

- 无 Authorization 返回 401。
- Bearer 格式错误返回 401。
- 合法 token 返回当前用户。
- token 对应用户不存在时返回 40404 或 40101，需一致。

### 8.5 AuthMiddleware

职责：

- 从 `Authorization` Header 读取 `Bearer <token>`。
- 校验 JWT 签名。
- 校验 token 类型必须为 access。
- 校验过期时间。
- 将 `userId` 放入 Gin context。

测试设计：

- 无 Header。
- Header 不是 Bearer 格式。
- 伪造签名。
- refresh token 用在受保护接口。
- 合法 token 能访问受保护接口。

---

## 9. 文档模块

### 9.1 GET `/api/docs`

用途：获取当前用户可访问的文档列表。

认证：是。

Query：

| 参数 | 默认 | 说明 |
|---|---|---|
| page | 1 | 页码 |
| pageSize | 20 | 每页数量，最大 100 |

业务流程：

1. 从 context 获取 userId。
2. 查询当前用户作为 owner 的文档。
3. 查询 doc_members 中当前用户参与的文档。
4. 合并去重。
5. 按 `updated_at desc` 排序。
6. 分页返回。

响应：

```json
{
  "code": 0,
  "data": {
    "items": [],
    "total": 0,
    "page": 1,
    "pageSize": 20
  }
}
```

测试设计：

- 用户只能看到自己的文档和成员文档。
- 非成员文档不出现。
- owner 文档不会因为也存在 member 记录而重复。
- 分页 total 正确。
- 默认按 updated_at 倒序。
- pageSize 超过 100 时限制到 100。

### 9.2 POST `/api/docs`

用途：创建文档，并自动创建默认子表格和 owner 成员记录。

认证：是。

请求：

```json
{
  "name": "销售数据表",
  "icon": "📊"
}
```

业务流程：

1. 开启事务。
2. 处理默认值：name 为空时使用 `未命名文档`，icon 为空时使用 `📄`。
3. 创建 document。
4. 创建默认 table，名称 `表1`，columns 为 `[]`。
5. 创建 doc_member，role 为 `owner`。
6. 提交事务。
7. 返回文档及 tables。

测试设计：

- 创建成功后产生 document、table、doc_member 三类记录。
- 任一步失败时事务回滚。
- 默认值正确。
- 返回结构包含默认表格。
- owner_id 等于当前用户。

### 9.3 GET `/api/docs/:id`

用途：获取文档详情和所有子表格，不返回行数据。

认证：是。

业务流程：

1. 查询文档是否存在。
2. 检查当前用户是否为成员。
3. 查询所有 tables。
4. 返回 DocumentWithTables。

测试设计：

- owner/editor/viewer 都可访问。
- 非成员返回 403。
- 不存在返回 404。
- 返回 tables 但不返回 rows。

### 9.4 PUT `/api/docs/:id`

用途：更新文档名称或图标。

认证：是，owner only。

请求：

```json
{
  "name": "新名称",
  "icon": "📈"
}
```

业务流程：

1. 查询文档。
2. 检查 owner 权限。
3. 只更新传入字段。
4. 更新 `updated_at`。
5. 返回更新后文档。

测试设计：

- owner 可更新。
- editor/viewer 不可更新。
- 只传 name 不影响 icon。
- 空 name 不应把名称改为空，返回 400 或使用默认值，需要实现中固定一种行为。建议返回 400。

### 9.5 DELETE `/api/docs/:id`

用途：删除文档及所有关联数据。

认证：是，owner only。

业务流程：

1. 查询文档。
2. 检查 owner 权限。
3. 开启事务。
4. 删除 rows。
5. 删除 tables。
6. 删除 operations。
7. 删除 doc_members。
8. 删除 doc_collab_states。
9. 删除 document。
10. 提交事务。

测试设计：

- owner 可删除。
- editor/viewer 不可删除。
- 删除后文档详情返回 404。
- 关联 rows/tables/members/collab state 被清理。
- 删除不存在文档返回 404。

---

## 10. 子表格和列模块

### 10.1 GET `/api/docs/:id/tables`

用途：获取文档内所有子表格。

认证：是，owner/editor/viewer。

测试设计：

- 成员可访问。
- 非成员返回 403。
- 不返回行数据。

### 10.2 POST `/api/docs/:id/tables`

用途：创建子表格。

认证：是，owner/editor。

请求：

```json
{
  "name": "表2"
}
```

业务流程：

1. 检查文档存在和编辑权限。
2. 如果 name 为空，根据现有表格数生成 `表N`。
3. 创建 columns 为空数组的 table。
4. 更新 document 的 `updated_at`。
5. 返回 table。

测试设计：

- 默认名称按已有数量递增。
- 删除过 `表2` 后再次创建的命名策略要稳定。建议使用当前表数量 + 1，不要求填补空洞。
- viewer 无法创建。

### 10.3 PUT `/api/docs/:id/tables/:tid`

用途：更新子表格名称、列定义、冻结设置，也承载列增删改动作。

认证：是，owner/editor。

请求模式一：整体更新。

```json
{
  "name": "Q1",
  "columns": [],
  "frozenRows": 1,
  "frozenCols": 0
}
```

请求模式二：动作更新。

```json
{
  "action": "addColumn",
  "column": {
    "name": "产品",
    "type": "text"
  }
}
```

支持 action：

| action | 请求字段 | 行为 |
|---|---|---|
| addColumn | column | 追加列，生成 ID 和默认宽度 |
| updateColumn | column | 根据 column.id 更新列 |
| deleteColumn | columnId | 从 columns 中移除列定义 |
| updateColumnWidth | columnId, width | 更新列宽 |

列校验：

- `id` 缺失时后端生成。
- `name` 必须非空。
- `type` 必须是支持类型。
- `width` 默认 200，最小 60，最大 500。
- `options` 仅 select/multiSelect 有效。
- `formula` 仅 formula 类型有意义。
- 删除列只删除列定义，不强制删除 rows.data 中已有 key。

测试设计：

- 更新表名。
- 设置 frozenRows/frozenCols。
- addColumn 自动生成 ID、默认宽度、追加到最后。
- updateColumn 不影响其他列。
- deleteColumn 后 columns 不包含该列，rows 旧数据仍保留。
- updateColumnWidth 小于 60 时钳制或返回 400，建议返回 400。
- 非法 column type 返回 400。
- tid 不属于 docId 时返回 404 或 403，建议 404，避免泄露资源关系。

### 10.4 DELETE `/api/docs/:id/tables/:tid`

用途：删除子表格和所有行数据。

认证：是，owner/editor。

业务流程：

1. 检查文档和表格。
2. 检查编辑权限。
3. 查询文档下表格数量。
4. 如果只剩 1 个表格，返回 40006。
5. 事务删除 rows、operations、table。
6. 更新 document `updated_at`。

测试设计：

- 不能删除最后一个子表格。
- 删除表格后对应 rows 被清理。
- viewer 不可删除。

---

## 11. 行数据模块

### 11.1 GET `/api/tables/:tid/rows`

用途：获取行数据，支持分页、排序、筛选、看板分组。

认证：是，owner/editor/viewer。

Query：

| 参数 | 默认 | 说明 |
|---|---|---|
| page | 1 | 页码 |
| pageSize | 100 | 每页数量，最大 500 |
| sort | created_at | 排序字段，可为列 ID |
| order | desc | asc 或 desc |
| filter | 无 | JSON 字符串 |
| groupBy | 无 | 列 ID，看板分组 |

业务流程：

1. 根据 tableId 找到 table 和 document。
2. 检查访问权限。
3. 解析分页。
4. 解析 filter。
5. 应用 JSONB 筛选。
6. 应用排序。
7. 分页返回。
8. 如果 groupBy 存在，额外返回 grouped。

筛选 MVP 格式：

```json
{
  "col_001": "苹果",
  "col_002": "100"
}
```

排序规则：

- 无 sort 时按 `created_at desc`。
- sort 为列 ID 时根据列类型排序。
- number 类型按数值排序。
- checkbox 类型按布尔排序。
- 其他类型按文本排序。

响应：

```json
{
  "code": 0,
  "data": {
    "rows": [],
    "total": 0,
    "page": 1,
    "pageSize": 100,
    "grouped": {}
  }
}
```

测试设计：

- 分页 total 正确。
- 非成员无法读取。
- 数字列排序按数值，不是字符串。
- 文本列排序稳定。
- filter 多条件是 AND。
- filter 非法 JSON 返回 400。
- groupBy 空值归入 `__empty__` 或空字符串分组，需要固定。建议使用 `__empty__`。

### 11.2 POST `/api/tables/:tid/rows`

用途：创建一行。

认证：是，owner/editor。

请求：

```json
{
  "data": {
    "col_001": "苹果",
    "col_002": 100
  }
}
```

业务流程：

1. 查询 table 和 document。
2. 检查编辑权限。
3. 根据 columns 校验 data。
4. 忽略不存在的列，或返回 400。建议返回 400，避免脏数据。
5. 为 autoNumber 列生成值。
6. 创建 row。
7. 写 operations。
8. 返回 row。

测试设计：

- 正常创建。
- created_by 等于当前用户。
- 不存在列 ID 返回 400。
- number 列传字符串返回 400，除非可安全转换，建议不隐式转换。
- select 值不在 options 中返回 400。
- multiSelect 必须是数组且每项在 options 中。
- checkbox 必须是 boolean。
- 创建失败时不写 operation。

### 11.3 PUT `/api/tables/:tid/rows/:rid`

用途：部分更新一行。

认证：是，owner/editor。

请求：

```json
{
  "data": {
    "col_001": "新值"
  }
}
```

业务流程：

1. 查询 row、table、document。
2. 检查 row 属于 table。
3. 检查编辑权限。
4. 校验传入字段。
5. 将传入字段 merge 到原 `data`。
6. 更新 `updated_at`。
7. 写 operations，payload 包含 before/after。
8. 返回完整 row。

测试设计：

- 部分更新保留未传字段。
- rid 不属于 tid 返回 404。
- viewer 无法更新。
- 类型不匹配时整次更新失败，原 row 不变。
- operation 记录 before/after。

### 11.4 DELETE `/api/tables/:tid/rows/:rid`

用途：删除一行。

认证：是，owner/editor。

业务流程：

1. 查询 row、table、document。
2. 检查编辑权限。
3. 事务删除 row。
4. 写 operation。
5. 返回 null。

测试设计：

- 删除成功后列表不再返回。
- 删除不存在 row 返回 404。
- 删除其他 table 的 row 返回 404。
- operation 中保存被删除行快照。

### 11.5 POST `/api/tables/:tid/rows/batch`

用途：批量新增行，用于粘贴导入。

认证：是，owner/editor。

请求：

```json
{
  "rows": [
    { "data": { "col_001": "A" } },
    { "data": { "col_001": "B" } }
  ]
}
```

业务流程：

1. 检查权限。
2. 校验 rows 非空，建议最多 1000。
3. 对每一行执行同 createRow 的校验。
4. 使用事务批量插入。
5. 写一条或多条 operation。建议写一条 `row.batch_create`。
6. 返回创建后的 rows。

测试设计：

- 全部合法时批量创建。
- 任一行非法时全部回滚。
- 空 rows 返回 400。
- 超过最大数量返回 400。

### 11.6 PUT `/api/tables/:tid/rows/batch`

用途：批量更新多行。

认证：是，owner/editor。

请求：

```json
{
  "rowIds": ["id1", "id2"],
  "data": {
    "col_003": "已完成"
  }
}
```

业务流程：

1. 检查权限。
2. 校验 rowIds 非空。
3. 确保所有 row 都属于 tid。
4. 校验 data。
5. 事务更新所有 row。
6. 写 operation。
7. 返回 updated 数量。

测试设计：

- 成功更新指定行。
- rowIds 中有不存在 ID 时整次失败。
- 类型错误时整次失败。
- 未指定 rowIds 返回 400。

### 11.7 DELETE `/api/tables/:tid/rows/batch`

用途：批量删除多行。

认证：是，owner/editor。

请求：

```json
{
  "rowIds": ["id1", "id2"]
}
```

业务流程：

1. 检查权限。
2. 校验 rowIds。
3. 查询行快照。
4. 事务删除。
5. 写 operation。
6. 返回 deleted 数量。

测试设计：

- 删除指定行。
- 不删除其他 table 的行。
- 空 rowIds 返回 400。

---

## 12. 字段类型校验

后端必须根据 table.columns 校验 rows.data。

| 类型 | 合法值 |
|---|---|
| text | string 或 null |
| number | number 或 null |
| select | string，且在 options 中 |
| multiSelect | string[]，每项在 options 中 |
| date | ISO 日期字符串 |
| checkbox | boolean |
| user | string userId，MVP 可只校验 string |
| phone | string |
| email | string，需符合 email 格式 |
| url | string，需符合 URL 格式 |
| attachment | object[]，含 fileId/name/url/size |
| autoNumber | 后端生成，不允许客户端写入 |
| formula | string，以 `=` 开头 |
| lookup | MVP 可暂不实现，传入时报 400 或作为只读 |

额外规则：

- 未定义列 ID 不允许写入。
- null 表示清空值。
- 空字符串对于 text 合法，对于 number 不合法。
- 批量操作必须使用同一套校验逻辑。

---

## 13. 上传模块

### 13.1 POST `/api/upload`

用途：上传附件文件或用户头像图片到本地目录。

认证：是。

请求：

- `multipart/form-data`
- 字段名：`file`

业务流程：

1. 检查登录状态。
2. 读取 multipart 文件。
3. 校验大小，默认最大 10MB。
4. 校验类型。
5. 根据上传用途决定目录。
6. 生成 UUID 文件名，保留扩展名。
7. 附件存储到 `uploads/files/{year}/{month}/`。
8. 用户头像存储到 `uploads/avatars/{year}/{month}/`。
9. 返回文件相对地址。

支持文件类型建议：

- 图片：png、jpg、jpeg、gif、webp
- 文档：pdf、doc、docx、xls、xlsx、csv、txt

头像上传规则：

- 头像只允许图片类型：png、jpg、jpeg、webp。
- 头像文件建议限制为 2MB。
- 用户表 `avatar` 字段保存返回的相对地址，例如 `/uploads/avatars/2026/05/avatar_uuid.png`。
- 不允许把远程 URL 直接写入 `avatar` 字段。

响应：

```json
{
  "code": 0,
  "data": {
    "fileId": "uuid",
    "filename": "report.pdf",
    "url": "/uploads/files/2026/05/uuid.pdf",
    "size": 1024000,
    "mimeType": "application/pdf"
  }
}
```

测试设计：

- 上传合法文件成功。
- 超过大小返回 40007。
- 不支持类型返回 40008。
- 文件名不会使用原始文件名作为存储名。
- 文件真实存在于目标目录。
- 头像上传返回 `/uploads/avatars/...` 相对地址。
- 用户头像字段只接受服务器上传后得到的相对地址。

### 13.2 GET `/uploads/*`

用途：本地开发时由 Gin 提供静态文件访问。生产环境可交给 Nginx。

测试设计：

- 已上传文件可访问。
- 不存在文件返回 404。

---

## 14. 协同模块

MVP 阶段可以先实现基础 WebSocket 房间广播，不必完整复刻 y-websocket 协议。但接口和数据结构要为 Yjs 接入保留空间。

### 14.1 WebSocket `/collab/:docId`

认证方式：

- Query：`?token=<access_token>`
- 或 Header：`Authorization: Bearer <token>`

业务流程：

1. 验证 token。
2. 验证用户是文档成员。
3. 加入 docId 对应房间。
4. 如果数据库已有 doc_collab_states，加载状态。
5. 接收客户端消息。
6. 广播给同房间其他连接。
7. 定时或连接关闭时保存最新状态。

消息建议：

```json
{
  "type": "update",
  "payload": "base64 encoded yjs update"
}
```

Awareness 消息：

```json
{
  "type": "awareness",
  "payload": {
    "userId": "uuid",
    "name": "张三",
    "avatar": "/uploads/avatars/2026/05/avatar_uuid.png",
    "cursor": {
      "rowId": "row_1",
      "colId": "col_1"
    },
    "color": "#409EFF"
  }
}
```

测试设计：

- 无 token 无法连接。
- 非成员无法连接。
- 两个客户端加入同一 docId，一个发送消息，另一个能收到。
- 不同 docId 房间互不广播。
- 断开连接后房间客户端数量减少。
- 保存和恢复 doc_collab_states 的逻辑可用。

---

## 15. 用户搜索

### GET `/api/users/search`

用途：为人员字段选择器提供用户搜索。

认证：是。

Query：

| 参数 | 说明 |
|---|---|
| q | 搜索关键词 |
| limit | 默认 20，最大 50 |

业务流程：

1. 校验登录。
2. 按 name 或 email 模糊查询。
3. 返回用户基础信息，不返回 password。

测试设计：

- 可按邮箱搜索。
- 可按名称搜索。
- password 不返回。
- limit 生效。

---

## 16. 测试总体要求

### 16.1 测试分层

必须至少包含：

- Handler 集成测试：使用 Gin test server + 测试数据库。
- 权限测试：覆盖 owner/editor/viewer/非成员。
- 数据校验测试：覆盖列类型和异常输入。
- 事务测试：批量操作失败时回滚。
- JWT 测试：覆盖 token 生成、过期、类型错误。

可选但推荐：

- 纯函数单元测试：分页解析、响应封装、字段校验、JWT 工具。
- WebSocket 测试：基础连接和广播。

### 16.2 测试数据库

建议使用独立测试库，例如：

```env
DB_NAME=spreadsheet_test
```

测试要求：

- 测试不能污染开发数据库。
- 每个测试或每个测试文件运行前清理表数据。
- 测试数据通过工厂函数创建，不要依赖固定 ID。
- 测试应验证数据库最终状态，而不是只验证 HTTP 文本。

### 16.3 合理测试设计原则

不要写“对答案”的测试：

- 不要只断言 `code == 0`。
- 不要在没有检查数据库状态的情况下声称创建成功。
- 不要用实现里的常量硬拼预期，应该从业务结果判断。
- 不要让测试依赖执行顺序。

应该写行为测试：

- 注册后真的能登录。
- 文档创建后真的有默认表格和 owner 成员。
- viewer 真的无法写入。
- 批量新增中有一行非法时数据库一行都不新增。
- 删除文档后关联数据真的不存在。
- 数字排序真的是 `2 < 10`，不是字符串排序的 `10 < 2`。

### 16.4 建议测试用例清单

认证：

- `TestRegisterCreatesUserAndReturnsTokens`
- `TestRegisterRejectsDuplicateEmail`
- `TestLoginRejectsWrongPassword`
- `TestRefreshRejectsAccessToken`
- `TestAuthMiddlewareRejectsMalformedBearer`

文档：

- `TestCreateDocCreatesDefaultTableAndOwnerMember`
- `TestListDocsReturnsOwnedAndMemberDocsOnly`
- `TestGetDocRejectsNonMember`
- `TestUpdateDocOwnerOnly`
- `TestDeleteDocCascadesRelatedData`

表格：

- `TestCreateTableRequiresEditor`
- `TestUpdateTableAddsColumnWithDefaults`
- `TestUpdateTableRejectsInvalidColumnType`
- `TestDeleteTableRejectsLastTable`
- `TestDeleteTableCascadesRows`

行：

- `TestCreateRowValidatesColumnTypes`
- `TestUpdateRowMergesPartialData`
- `TestUpdateRowRejectsUnknownColumn`
- `TestListRowsSortsNumberColumnNumerically`
- `TestListRowsFiltersJSONBFields`
- `TestBatchCreateRowsRollsBackOnInvalidRow`
- `TestBatchUpdateRowsRejectsForeignRow`
- `TestBatchDeleteRowsDeletesOnlyRequestedRows`

上传：

- `TestUploadFileStoresFileWithGeneratedName`
- `TestUploadRejectsOversizedFile`
- `TestUploadRejectsUnsupportedType`

协同：

- `TestCollabRejectsMissingToken`
- `TestCollabRejectsNonMember`
- `TestCollabBroadcastsWithinSameDocOnly`

---

## 17. 验收标准

后端完成后，必须满足：

- `go test ./...` 通过。
- `air -c .air.toml` 可启动服务。
- `GET /health` 返回 200。
- 数据库 AutoMigrate 能创建所有表。
- 所有 API 响应遵守统一格式。
- 所有受保护接口无 token 时返回 401。
- 权限模型符合本文档。
- 主要业务接口均有测试覆盖。
- README 或接口文档中写明启动方式和环境变量。

建议手动验收顺序：

1. 注册用户 A。
2. 登录用户 A。
3. 创建文档，确认默认表格存在。
4. 新增列。
5. 新增行。
6. 查询行并测试排序筛选。
7. 更新行。
8. 删除行。
9. 上传文件。
10. 删除文档，确认关联数据清理。

---

## 18. 建议实现顺序

建议 Claude 按以下顺序开发，减少返工：

1. 配置加载、数据库连接、统一响应、错误码。
2. 数据模型和 AutoMigrate。
3. JWT、bcrypt、认证中间件。
4. Auth API 和测试。
5. 文档 API 和测试。
6. 子表格/列 API 和测试。
7. 行数据 API、字段校验、排序筛选和测试。
8. 批量操作和事务测试。
9. 上传 API 和测试。
10. 用户搜索。
11. 基础 WebSocket 协同。
12. 补充 README、环境变量说明、手动验收步骤。

---

## 19. 暂缓或可降级实现

为了先完成后端主线，以下内容可暂缓，但需要留出接口或注释说明：

- 完整公式计算引擎：后端 MVP 可只校验 formula 字段为字符串，实际计算交给前端。
- 完整 y-websocket 协议兼容：MVP 可先实现房间广播和状态保存。
- 成员邀请和权限管理 API：当前先通过内部测试数据或后续接口扩展。
- 复杂筛选条件：MVP 先支持等值 AND 筛选。
- P2 字段 lookup：先不实现。
- 操作历史撤销/重做：先只记录 operations，不提供撤销 API。

---

最后更新：2026-05-21
---

## API Alignment Notes (2026-05-21)

1. WebSocket collaboration endpoint
   - Primary: `GET /api/collab/:docId`
   - Compatibility: `GET /collab/:docId`
   - Both route to the same handler and enforce the same auth rules.

2. Column options endpoint
   - Added: `GET /api/tables/:tid/columns/:cid/options`
   - Permission: doc member (`owner/editor/viewer`) can read.
   - Behavior:
     - 404 when table or column does not exist.
     - 400 when column type is not `select` / `multiSelect`.
     - 200 with `{ columnId, options }` when valid.

3. Batch delete operation semantics
   - Operation type is `row.batch_delete` (single operation record).
   - Payload includes:
     - `row_ids`
     - `deleted_count`
     - `rows_snapshot`
